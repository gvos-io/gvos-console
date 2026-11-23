// Tenant portal plane (FR-PORTAL-001/002): proxies /v1/tenant/*
// for JWT users whose tenant_id is non-empty. Structural isolation:
// RequirePortal (router wrapper) rejects ops users; the handler maps
// /api/v1/portal/* → core /v1/tenant/* and passes the CORE key — the
// core key itself is tenant-scoped or the admin key with the tenant
// plane's own per-key filtering (core enforces scoping by key).
package server

import (
	"io"
	"net/http"
	"strings"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

const portalPrefix = "/api/v1/portal"
const coreTenantPrefix = "/v1/tenant"

// portalCorePath maps console portal paths onto core tenant paths.
// One path rewrites (console layout ≠ core layout); the rest mirror.
func portalCorePath(r *http.Request) string {
	p := r.URL.Path
	if p == portalPrefix+"/dashboard/stats" {
		return coreTenantPrefix + "/stats" // FR-DASH-002 spec: GET /v1/tenant/stats
	}
	return coreTenantPrefix + strings.TrimPrefix(p, portalPrefix)
}

// portalGet: read path for tenant users (stats/me/accounts/cdrs/...).
func (a *App) portalGet(w http.ResponseWriter, r *http.Request) {
	resp, err := a.core.GetJSON(r.Context(), portalCorePath(r)+"?"+r.URL.RawQuery,
		httpx.RequestIDFrom(r.Context()))
	a.forward(w, resp, err)
}

// portalWrite: tenant webhooks create/delete — the only tenant-plane
// writes; audited with the tenant's identity.
func (a *App) portalWrite(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "unreadable body")
		return
	}
	resp, coreErr := a.core.Do(r.Context(), r.Method, portalCorePath(r), body,
		httpx.RequestIDFrom(r.Context()), "")
	if resp == nil && coreErr != nil {
		httpx.CoreUnavailable(w, coreErr)
		return
	}
	success := coreErr == nil
	code := ""
	if !success {
		code = coreErrCode(coreErr)
	}
	a.audit.Log(r, audit.Entry{
		Action:        "portal." + strings.ToLower(r.Method),
		ResourceType:  "portal",
		ResourceID:    lastSegment(portalCorePath(r)),
		Success:       success,
		ErrorCode:     code,
		PayloadDigest: audit.Digest(body),
	})
	a.forward(w, resp, coreErr)
}
