// Ops-plane generic passthrough proxy (FR-PLAT-002 umbrella; M1 FRs).
//
// Every ops route goes through here: RBAC was checked by the router
// wrapper; the handler maps the console path onto the core admin
// path, forwards, and audits write outcomes. Money routes (topup,
// account create) use the dedicated idempotent wrapper instead.
package server

import (
	"io"
	"net/http"
	"strings"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/bff/coreclient"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

// coreRoute maps a console request onto the core admin plane.
// prefix: "/api/v1/ops" → core "/v1/admin".
const opsPrefix = "/api/v1/ops"
const coreAdminPrefix = "/v1/admin"

func corePath(r *http.Request) string {
	return coreAdminPrefix + strings.TrimPrefix(r.URL.Path, opsPrefix)
}

// proxyGet is the read path: no audit, cache-free, envelope passthrough.
func (a *App) proxyGet(w http.ResponseWriter, r *http.Request) {
	resp, err := a.core.GetJSON(r.Context(), corePath(r)+"?"+r.URL.RawQuery,
		httpx.RequestIDFrom(r.Context()))
	a.forward(w, resp, err)
}

// forward writes a core response through. coreErr non-nil with a
// non-nil resp is a BUSINESS error (core 4xx with envelope) —
// forward status+body as-is; nil resp means transport failure → 503.
func (a *App) forward(w http.ResponseWriter, resp *coreclient.Response, err error) {
	if err != nil {
		if resp == nil {
			httpx.CoreUnavailable(w, err)
			return
		}
		// Business error: pass the core status + envelope through.
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(resp.Status)
		_, _ = w.Write(resp.Body)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(resp.Status)
	_, _ = w.Write(resp.Body)
}

// proxyWrite is the write path: forwards the body, audits outcome.
// action feeds the audit trail; resource id comes from the path.
// The client's Idempotency-Key (when present) is forwarded verbatim —
// same contract as proxyMoney: core endpoints wrapped in withIdempotency
// (packages, webhooks, keys, ...) dedupe browser retries through the
// proxy; endpoints without it ignore the header. Overlong keys are
// rejected with 400 before any upstream call.
func (a *App) proxyWrite(w http.ResponseWriter, r *http.Request, action string) {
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

	resp, coreErr := a.core.Do(r.Context(), r.Method, corePath(r), body,
		httpx.RequestIDFrom(r.Context()), idemKey, "")

	if coreErr != nil {
		if resp == nil {
			httpx.CoreUnavailable(w, coreErr)
			return
		}
		// Business failure (4xx from core): audit failed, forward error.
		a.audit.Log(r, audit.Entry{
			Action: action, ResourceType: routeResource(corePath(r)),
			ResourceID: lastSegment(corePath(r)),
			Success:    false, ErrorCode: coreErrCode(coreErr),
			PayloadDigest: audit.Digest(body),
		})
		a.forward(w, resp, coreErr)
		return
	}

	a.audit.Log(r, audit.Entry{
		Action: action, ResourceType: routeResource(corePath(r)),
		ResourceID: lastSegment(corePath(r)),
		Success:    true, PayloadDigest: audit.Digest(body),
	})
	a.forward(w, resp, nil)
}

func lastSegment(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 && i+1 < len(path) {
		return path[i+1:]
	}
	return ""
}

func routeResource(corePath string) string {
	// /v1/admin/{resource}... → resource
	p := strings.TrimPrefix(corePath, "/v1/admin/")
	if i := strings.Index(p, "/"); i > 0 {
		return p[:i]
	}
	return p
}

func coreErrCode(err error) string {
	if ce, ok := err.(*coreclient.CoreError); ok {
		return ce.Code
	}
	return "CORE_UNAVAILABLE"
}
