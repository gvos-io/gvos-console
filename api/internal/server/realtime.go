// Realtime hub (FR-RT-001): optional read-only NATS subscription on
// gvos.* events fanned out to browser SSE connections. Hard rule
// (AGENTS.md #4 + tech-design §11): console NEVER publishes billing
// commands; subscription is strictly one-way.
//
// Degraded mode (no CONSOLE_NATS_URL): the SSE stream carries core
// /v1/stats snapshots on a slow ticker so the dashboard live view
// still works — stats are an unauthenticated monitoring plane.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

// Event is one realtime item pushed to browsers.
type Event struct {
	Kind    string          `json:"kind"` // cdr|risk_alert|admin_changed|stats|alertmanager
	Subject string          `json:"subject,omitempty"`
	Data    json.RawMessage `json:"data"`
	At      time.Time       `json:"at"`
}

type hub struct {
	mu   sync.RWMutex
	subs map[chan Event]struct{}
}

func newHub() *hub {
	return &hub{subs: map[chan Event]struct{}{}}
}

func (h *hub) subscribe() (chan Event, func()) {
	ch := make(chan Event, 64)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
		close(ch)
	}
}

func (h *hub) hasSubscribers() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.subs) > 0
}

func (h *hub) broadcast(ev Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.subs {
		select {
		case ch <- ev:
		default: // slow browser: drop rather than block the NATS pump
		}
	}
}

// startRealtime wires the NATS subscription (when configured) and
// the degraded-mode stats ticker.
func (a *App) startRealtime() {
	a.hub = newHub()

	if a.cfg.NATSURL == "" {
		log.Printf("realtime: NATS not configured — SSE runs in stats-snapshot mode")
	} else if err := a.subscribeNATS(); err != nil {
		// NATS down is NOT fatal: fall back to snapshot mode.
		log.Printf("realtime: NATS subscribe failed (%v) — stats-snapshot mode", err)
	}

	// Snapshot ticker (both modes; useful as a keepalive too). Skips
	// the core round trip when nobody is watching.
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for range t.C {
			if a.hub.hasSubscribers() {
				a.pushStatsSnapshot()
			}
		}
	}()
}

// subscribeNATS attaches read-only subscriptions for the ops-visible
// subject set. Publish side stays empty on purpose.
func (a *App) subscribeNATS() error {
	nc, err := nats.Connect(a.cfg.NATSURL,
		nats.Name("gvos-console-readonly"),
		nats.MaxReconnects(-1))
	if err != nil {
		return err
	}
	a.natsConn = nc

	subjects := []string{
		"gvos.cdr.completed",
		"gvos.risk.alert",
		"gvos.risk.blocked",
		"gvos.admin.changed",
		"gvos.recording.completed",
	}
	for _, subj := range subjects {
		s := subj
		if _, err := nc.Subscribe(s, func(m *nats.Msg) {
			a.hub.broadcast(Event{
				Kind:    eventKind(s),
				Subject: s,
				Data:    json.RawMessage(m.Data),
				At:      time.Now(),
			})
		}); err != nil {
			return fmt.Errorf("subscribe %s: %w", s, err)
		}
	}
	log.Printf("realtime: subscribed %d subjects on NATS", len(subjects))
	return nil
}

func eventKind(subject string) string {
	switch {
	case subject == "gvos.cdr.completed":
		return "cdr"
	case subject == "gvos.admin.changed":
		return "admin_changed"
	case subject == "gvos.recording.completed":
		return "recording"
	default:
		return "risk"
	}
}

// pushStatsSnapshot broadcasts the cached (or fresh) core stats so
// disconnected-from-NATS consoles still see a live-ish dashboard.
func (a *App) pushStatsSnapshot() {
	body := a.currentStatsSnapshot()
	if body == nil {
		return
	}
	a.hub.broadcast(Event{
		Kind: "stats",
		Data: json.RawMessage(body),
		At:   time.Now(),
	})
}

func (a *App) currentStatsSnapshot() []byte {
	a.cache.mu.Lock()
	cached, fresh := a.cache.body, time.Now().Before(a.cache.expiresAt)
	a.cache.mu.Unlock()
	if fresh {
		return cached
	}
	resp, err := a.core.GetJSON(context.Background(), "/v1/stats", "")
	if err != nil || resp.Status != http.StatusOK {
		return nil
	}
	a.storeStatsCache(resp.Body)
	return resp.Body
}

// SSE: GET /api/v1/ops/realtime/stream (FR-RT-001 browser side).
// Permission-gated like every ops route; events are ops-scoped
// (tenant SSE is a later portal nicety).
func (a *App) RealtimeStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no") // nginx: don't buffer SSE
	w.WriteHeader(http.StatusOK)

	ch, unsub := a.hub.subscribe()
	defer unsub()

	// Initial hello so the client knows the stream is alive.
	writeSSE(w, Event{Kind: "hello", At: time.Now()})
	flusher.Flush()

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			writeSSE(w, ev)
			flusher.Flush()
		case <-heartbeat.C:
			// comment frame keeps proxies from idling the connection out
			_, _ = w.Write([]byte(": ping\n\n"))
			flusher.Flush()
		}
	}
}

func writeSSE(w http.ResponseWriter, ev Event) {
	b, err := json.Marshal(ev)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Kind, b)
}
