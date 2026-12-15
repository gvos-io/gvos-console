// Money-route handler (FR-ACCT-003).
//
// Idempotency authority lives in core: its money endpoints (account
// create, topup) are wrapped in withIdempotency, so forwarding the
// client's Idempotency-Key verbatim is what dedupes a browser retry.
// Console keeps an AUDIT-ONLY record of keyed requests (key, request
// hash, time, outcome summary) in console_idempotency_keys for
// incident review — it never replays, 409s or blocks.
//
// A request WITHOUT a client key passes through untouched: the old
// BFF-generated per-request UUID could never match the browser's
// retry (every attempt minted a fresh key), so it deduped nothing at
// either layer while polluting both idempotency registries.
package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/rbac"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

// idemTTL mirrors cfg.IdempotencyTTL (24h default): audit records age
// out with the same horizon the hourly housekeeping sweep purges on.
func (a *App) idemTTL() time.Duration {
	if a.cfg.IdempotencyTTL > 0 {
		return a.cfg.IdempotencyTTL
	}
	return 24 * time.Hour
}

// proxyMoney forwards a money write (topup, account create) to core:
//  1. read the client's Idempotency-Key header (empty = plain call,
//     no idempotency pretense; coreclient omits the header then);
//  2. call core with the key forwarded verbatim — core's
//     withIdempotency replays/dedupes retries of the same key;
//  3. keyed calls leave an audit record (first outcome per key+route
//     wins; PutIdem ignores the unique-constraint conflict);
//  4. audit-log the outcome and forward the response as-is.
func (a *App) proxyMoney(w http.ResponseWriter, r *http.Request, action string) {
	claims := rbac.ClaimsFrom(r)

	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unreadable body")
		return
	}

	idemKey := r.Header.Get("Idempotency-Key")
	if len(idemKey) > 128 {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "idempotency key too long")
		return
	}

	route := r.Method + " " + corePath(r)

	resp, coreErr := a.core.Do(r.Context(), r.Method, corePath(r), body,
		httpx.RequestIDFrom(r.Context()), idemKey, "")

	if resp == nil && coreErr != nil {
		httpx.CoreUnavailable(w, coreErr)
		return
	}

	// Audit-only idempotency record (key, hash, time, outcome summary)
	// for troubleshooting. Storage failure never blocks the money path.
	if idemKey != "" {
		if err := a.st.PutIdem(r.Context(), &store.IdemRecord{
			UserID:         claims.Sub,
			IdemKey:        idemKey,
			Route:          route,
			RequestHash:    audit.Digest(body),
			ResponseStatus: resp.Status,
			ResponseBody:   resp.Body,
			ExpiresAt:      time.Now().Add(a.idemTTL()),
		}); err != nil {
			// Best effort: core's own idempotency is the real guard.
		}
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
