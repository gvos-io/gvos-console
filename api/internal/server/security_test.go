// Security regression tests for the audit fixes.
package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gvos-io/gvos-console/api/internal/auth"
	"github.com/gvos-io/gvos-console/api/internal/conf"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

// Timing guard: unknown-user login must burn the same argon2id work
// as known-user (the dummy-hash check), within generous bounds.
func TestLoginTimingGuard(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer core.Close()

	app, _ := newTestApp(t, core)
	h := app.Routes()

	warmup := postJSON(h, "/api/v1/auth/login", "", `{"username":"admin","password":"wrong-pass-xxx"}`)
	if warmup.Code != 401 {
		t.Fatalf("warmup: %d", warmup.Code)
	}

	measure := func(user, pass string) time.Duration {
		start := time.Now()
		rec := postJSON(h, "/api/v1/auth/login", "", `{"username":"`+user+`","password":"`+pass+`"}`)
		if rec.Code != 401 {
			t.Fatalf("expected 401 for %s, got %d", user, rec.Code)
		}
		return time.Since(start)
	}

	// Unknown user (dummy path) vs known user (real hash path):
	// both run argon2id; the delta must stay far below the argon2
	// cost itself (we assert a loose 60% band to stay CI-stable).
	unknown := measure("no-such-user-zz", "wrong-pass-xxx")
	known := measure("admin", "wrong-pass-xxx")
	if unknown < known/3 {
		t.Fatalf("unknown-user login %v suspiciously faster than known-user %v (enumeration window)", unknown, known)
	}
	// And both must be slow enough to include the hash (~>=10ms).
	if known < 10*time.Millisecond {
		t.Fatalf("known-user rejection %v too fast: no argon2 work happened", known)
	}
}

// safeRecorder wraps an httptest.ResponseRecorder so an SSE test can
// poll the body WHILE the handler goroutine writes it. The recorder's
// Body is a plain bytes.Buffer and its reads bypass the recorder's own
// lock — the raw poll raced the stream writes under -race.
type safeRecorder struct {
	mu  sync.Mutex
	rec *httptest.ResponseRecorder
}

func (s *safeRecorder) Header() http.Header { return s.rec.Header() }

func (s *safeRecorder) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rec.Write(p)
}

func (s *safeRecorder) WriteHeader(code int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rec.WriteHeader(code)
}

// Flush keeps the http.Flusher contract the SSE handler asserts.
func (s *safeRecorder) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rec.Flush()
}

func (s *safeRecorder) body() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rec.Body.String()
}

func (s *safeRecorder) contentType() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rec.Header().Get("Content-Type")
}

// SSE query-token fallback must ONLY work on the stream route.
func TestQueryTokenScope(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer core.Close()

	app, _ := newTestApp(t, core)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	// Non-stream route with query token: rejected (header-only).
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/ops/dashboard/stats?access_token="+tok, nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("query token must not authenticate non-stream routes, got %d", rec.Code)
	}

	// Stream route with query token: accepted and upgraded. The
	// handler blocks until the stream closes — cancel the request
	// context and run it on a goroutine, then sample the prefix
	// through the mutex-guarded recorder.
	ctx, cancel := context.WithCancel(context.Background())
	rec2 := &safeRecorder{rec: httptest.NewRecorder()}
	req2 := httptest.NewRequest("GET", "/api/v1/ops/realtime/stream?access_token="+tok, nil).WithContext(ctx)
	done := make(chan struct{})
	go func() {
		h.ServeHTTP(rec2, req2)
		close(done)
	}()
	// The hello frame lands within milliseconds.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !strings.Contains(rec2.body(), "event: hello") {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	if !strings.Contains(rec2.body(), "event: hello") {
		t.Fatalf("stream did not send hello: %s", rec2.body())
	}
	if !strings.Contains(rec2.contentType(), "text/event-stream") {
		t.Fatalf("expected SSE content type, got %s", rec2.contentType())
	}
}

// Task download rejects non-UUID ids before any filesystem use.
func TestTaskDownloadUUIDWhitelist(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer core.Close()

	app, _ := newTestApp(t, core)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	for _, bad := range []string{"%2e%2e%2fetc%2fpasswd", "not-a-uuid", "short", "GGGGGGGG-GGGG-GGGG-GGGG-GGGGGGGGGGGG"} {
		rec := get(h, "/api/v1/tasks/"+bad+"/download", tok)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("id %q should 400, got %d", bad, rec.Code)
		}
	}
}

// Login failure for unknown user still audits.
func TestUnknownUserAudited(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer core.Close()

	app, fs := newTestApp(t, core)
	h := app.Routes()
	postJSON(h, "/api/v1/auth/login", "", `{"username":"ghost-user","password":"whatever-pass"}`)

	// audit.Log is async (3s budget); poll briefly for the write.
	found := false
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && !found {
		for _, a := range fs.audits {
			if a.Action == "auth.login_failed" && a.ActorUsername == "ghost-user" {
				found = true
			}
		}
		if !found {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if !found {
		t.Fatal("unknown-user login failure not audited")
	}
}

// DummyHash is stable and verifies harmlessly.
func TestDummyHashStable(t *testing.T) {
	h1 := auth.DummyHash()
	h2 := auth.DummyHash()
	if h1 != h2 {
		t.Fatal("dummy hash not memoized")
	}
	if !strings.HasPrefix(h1, "$argon2id$") {
		t.Fatalf("dummy hash not argon2id: %s", h1[:12])
	}
	auth.CheckPassword("x", h1) // just must not panic
}

var _ = conf.Config{}
var _ = store.ErrNotFound
