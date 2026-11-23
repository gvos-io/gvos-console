// Ops-plane handlers: dashboard proxy (FR-DASH-001) and audit query
// (FR-PLAT-005). Core responses pass through unmodified — no billing
// reinterpretation (AGENTS.md hard constraint #5).
package server

import (
	"net/http"
	"strconv"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

// DashboardStats proxies core GET /v1/stats with a short in-process
// cache (tech-design: stats TTL ~10s to shield core from refresh
// spam). Core is an unauthenticated monitoring plane — the BFF still
// requires ops.dashboard.read, so the browser never sees it raw.
func (a *App) DashboardStats(w http.ResponseWriter, r *http.Request) {
	if a.serveStatsCache(w, r) {
		return
	}
	resp, err := a.core.GetJSON(r.Context(), "/v1/stats", httpx.RequestIDFrom(r.Context()))
	if err != nil {
		httpx.CoreUnavailable(w, err)
		return
	}
	// 200-only caching; error bodies are never cached.
	a.writeCoreJSON(w, resp.Status, resp.Body, resp.Status == http.StatusOK)
}

// AuditList serves GET /api/v1/audit (FR-PLAT-005): cursor page with
// actor/action filters.
func (a *App) AuditList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	page, err := a.st.ListAudits(r.Context(),
		q.Get("actor"), q.Get("action"), q.Get("cursor"), limit)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "bad audit query")
		return
	}
	items := make([]map[string]any, 0, len(page.Items))
	for _, it := range page.Items {
		items = append(items, map[string]any{
			"id":             it.ID,
			"actor_user_id":  it.ActorUserID,
			"actor_username": it.ActorUsername,
			"action":         it.Action,
			"resource_type":  it.ResourceType,
			"resource_id":    it.ResourceID,
			"request_id":     it.RequestID,
			"ip":             it.IP,
			"success":        it.Success,
			"error_code":     it.ErrorCode,
			"payload_digest": it.PayloadDigest,
			"created_at":     it.CreatedAt,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.CursorPage[map[string]any]{
		Items:      items,
		NextCursor: page.NextCursor,
	})
}

// writeCoreJSON forwards a core response body with its own status.
func (a *App) writeCoreJSON(w http.ResponseWriter, status int, body []byte, cacheable bool) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if cacheable {
		a.storeStatsCache(body)
	}
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
