// OIDC/SSO extension point (PRD P2 / M3). Not a full IdP integration —
// exposes discovery config so deployers can wire an IdP later without
// reshaping auth routes.
package server

import (
	"net/http"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

// OIDCConfig returns whether OIDC is enabled and the configured
// issuer/client_id (secrets never leave the process).
func (a *App) OIDCConfig(w http.ResponseWriter, r *http.Request) {
	enabled := a.cfg.OIDCIssuer != "" && a.cfg.OIDCClientID != ""
	out := map[string]any{
		"enabled":   enabled,
		"issuer":    a.cfg.OIDCIssuer,
		"client_id": a.cfg.OIDCClientID,
		"scopes":    []string{"openid", "profile", "email"},
	}
	if !enabled {
		out["note"] = "Set CONSOLE_OIDC_ISSUER + CONSOLE_OIDC_CLIENT_ID to enable SSO; callback/token exchange not wired in this build."
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// OIDCStart is a placeholder for the authorization redirect.
func (a *App) OIDCStart(w http.ResponseWriter, r *http.Request) {
	if a.cfg.OIDCIssuer == "" || a.cfg.OIDCClientID == "" {
		httpx.Error(w, http.StatusNotImplemented, "OIDC_DISABLED", "OIDC is not configured")
		return
	}
	httpx.Error(w, http.StatusNotImplemented, "OIDC_PENDING",
		"OIDC issuer configured but authorization-code exchange is not implemented yet; use password login")
}
