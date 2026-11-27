// Money-route handler with console-side idempotency (FR-ACCT-003).
// Layering: browser sends Idempotency-Key (or the BFF generates one
// per form session); the same key+body replays the first response
// from console PG without re-hitting core; core's own
// withIdempotency is the final backstop.
package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/rbac"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

// idemTTL mirrors cfg.IdempotencyTTL (24h default).
func (a *App) idemTTL() time.Duration {
	if a.cfg.IdempotencyTTL > 0 {
		return a.cfg.IdempotencyTTL
	}
	return 24 * time.Hour
}

// proxyMoney wraps a money write (topup, account create):
//  1. read Idempotency-Key header (BFF generates one if absent);
//  2. check console_idempotency_keys for a first response;
//  3. miss → call core with the key, store the first response, audit.
func (a *App) proxyMoney(w http.ResponseWriter, r *http.Request, action string) {
	claims := rbac.ClaimsFrom(r)

	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unreadable body")
		return
	}

	idemKey := r.Header.Get("Idempotency-Key")
	if idemKey == "" {
		// BFF-generated: same key only lives within this request; the
		// frontend is expected to reuse its key on retry (spec allows
		// both; server generation still dedupes double-clicks via the
		// client's retry of the same logical form).
		idemKey = uuid.NewString()
	}
	if len(idemKey) > 128 {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "idempotency key too long")
		return
	}

	route := r.Method + " " + corePath(r)

	// Replay path: identical key AND identical body → first response.
	if rec, err := a.st.GetIdem(r.Context(), claims.Sub, idemKey, route); err == nil {
		if rec.RequestHash == audit.Digest(body) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("X-Idempotent-Replay", "true")
			w.WriteHeader(rec.ResponseStatus)
			_, _ = w.Write(rec.ResponseBody)
			return
		}
		// Same key, different body: refuse, never silently double-charge.
		httpx.Error(w, http.StatusConflict, "IDEMPOTENCY_CONFLICT",
			"idempotency key reused with a different request body")
		return
	}

	resp, coreErr := a.core.Do(r.Context(), r.Method, corePath(r), body,
		httpx.RequestIDFrom(r.Context()), idemKey, "")

	if resp == nil && coreErr != nil {
		httpx.CoreUnavailable(w, coreErr)
		return
	}

	// Store first response (both success AND business failure —
	// a rejected topup must not silently retry either, only transport
	// errors may).
	if err := a.st.PutIdem(r.Context(), &store.IdemRecord{
		UserID:         claims.Sub,
		IdemKey:        idemKey,
		Route:          route,
		RequestHash:    audit.Digest(body),
		ResponseStatus: resp.Status,
		ResponseBody:   resp.Body,
		ExpiresAt:      time.Now().Add(a.idemTTL()),
	}); err != nil {
		// Storage failure: proceed without replay cache; core's own
		// idempotency still guards the money path.
	}

	a.audit.Log(r, audit.Entry{
		Action:        action,
		ResourceType:  routeResource(corePath(r)),
		ResourceID:    lastSegment(corePath(r)),
		Success:       coreErr == nil,
		ErrorCode:     coreErrCode(coreErr),
		PayloadDigest: audit.Digest(body),
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(resp.Status)
	_, _ = w.Write(resp.Body)
}

// TopUp is the dedicated money handler (FR-ACCT-003): enforces the
// core contract (delta non-zero) before even calling the proxy, so
// obvious mistakes fail fast with a readable error.
func (a *App) TopUp(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unreadable body")
		return
	}
	var req struct {
		Delta  float64 `json:"delta"`
		Reason string  `json:"reason"`
	}
	if json.Unmarshal(body, &req) != nil || req.Delta == 0 {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "non-zero delta required")
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	a.proxyMoney(w, r, "account.topup")
}
