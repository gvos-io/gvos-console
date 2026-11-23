// Alert center (FR-RT-002): Alertmanager webhook ingestion into
// console PG + a list API. The ingest endpoint is unauthenticated
// by design (Alertmanager has no JWT) but path-secret-gated:
// CONSOLE_ALERT_SECRET must be provided as ?token= or X-Alert-Token.
package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

// AlertmanagerPayload is the standard webhook body
// (https://prometheus.io/docs/alerting/latest/configuration/#webhook_config).
type AlertmanagerPayload struct {
	Alerts []struct {
		Status string `json:"status"`
		Labels struct {
			AlertName string `json:"alertname"`
			Severity  string `json:"severity"`
			Instance  string `json:"instance"`
		} `json:"labels"`
		Annotations  map[string]string `json:"annotations"`
		StartsAt     time.Time         `json:"startsAt"`
		EndsAt       *time.Time        `json:"endsAt"`
		GeneratorURL string            `json:"generatorURL"`
	} `json:"alerts"`
}

// AlertIngest: POST /api/v1/alerts/ingest?token=... — Alertmanager target.
func (a *App) AlertIngest(w http.ResponseWriter, r *http.Request) {
	if a.cfg.AlertSecret == "" {
		// Ingest not configured: refuse closed.
		httpx.Error(w, http.StatusServiceUnavailable, "ALERTS_DISABLED", "alert ingestion not configured")
		return
	}
	token := r.URL.Query().Get("token")
	if token == "" {
		token = r.Header.Get("X-Alert-Token")
	}
	if token != a.cfg.AlertSecret {
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "bad alert token")
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unreadable body")
		return
	}
	var payload AlertmanagerPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "invalid alertmanager payload")
		return
	}

	n := 0
	for _, alert := range payload.Alerts {
		labels, _ := json.Marshal(alert.Labels)
		annotations, _ := json.Marshal(alert.Annotations)
		rec := &store.Alert{
			ID:           uuid.NewString(),
			Fingerprint:  alert.Labels.AlertName + "|" + alert.Labels.Instance,
			Status:       alert.Status,
			Name:         alert.Labels.AlertName,
			Severity:     alert.Labels.Severity,
			Instance:     alert.Labels.Instance,
			Annotations:  string(annotations),
			Labels:       string(labels),
			StartsAt:     alert.StartsAt,
			GeneratorURL: alert.GeneratorURL,
		}
		if err := a.st.UpsertAlert(r.Context(), rec); err != nil {
			continue // individual alert failures don't 500 the batch
		}
		n++
	}
	// Realtime nudge: tell connected consoles new alerts exist.
	a.hub.broadcast(Event{
		Kind: "alertmanager",
		Data: json.RawMessage(`{"ingested":` + strconv.Itoa(n) + `}`),
		At:   time.Now(),
	})

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ingested": n})
}

// AlertList: GET /api/v1/alerts — ops dashboard side (FR-RT-002 UI data).
func (a *App) AlertList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 50
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	alerts, err := a.st.ListAlerts(r.Context(), q.Get("status"), q.Get("severity"), limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "alert list failed")
		return
	}
	items := make([]map[string]any, 0, len(alerts))
	for _, al := range alerts {
		items = append(items, map[string]any{
			"id": al.ID, "status": al.Status, "name": al.Name,
			"severity": al.Severity, "instance": al.Instance,
			"annotations": json.RawMessage(orEmptyJSON(al.Annotations)),
			"starts_at": al.StartsAt, "resolved_at": al.ResolvedAt,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.CursorPage[map[string]any]{Items: items})
}

func orEmptyJSON(s string) string {
	if s == "" {
		return "{}"
	}
	return s
}
