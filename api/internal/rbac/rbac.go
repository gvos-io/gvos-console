// Package rbac: permission middleware and helpers (FR-PLAT-004).
// Route handlers declare the permission they require; JWT perms are
// the source of truth server-side (front-end hiding is cosmetic).
package rbac

import (
	"context"
	"net/http"

	"github.com/gvos-io/gvos-console/api/internal/auth"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

type ctxKey int

const ctxClaims ctxKey = iota

func contextWithClaims(ctx context.Context, c *auth.Claims) context.Context {
	return context.WithValue(ctx, ctxClaims, c)
}

// WithClaims stores verified claims into the request context.
func WithClaims(r *http.Request, c *auth.Claims) *http.Request {
	return r.WithContext(contextWithClaims(r.Context(), c))
}

// ClaimsFrom retrieves the verified claims (nil when unauthenticated).
func ClaimsFrom(r *http.Request) *auth.Claims {
	if v, ok := r.Context().Value(ctxClaims).(*auth.Claims); ok {
		return v
	}
	return nil
}

// Require verifies the JWT and asserts the permission. tenant users
// are structurally rejected from the ops plane (FR-PORTAL-001) before
// any permission check — belt and braces, since a tenant-scoped
// account should never carry ops permissions.
func Require(m *auth.Manager, permission string) func(http.Handler) http.Handler {
	return require(m, permission, auth.BearerFrom)
}

// RequireStream is Require with the SSE query-token fallback
// (only the realtime stream uses it).
func RequireStream(m *auth.Manager, permission string) func(http.Handler) http.Handler {
	return require(m, permission, auth.BearerOrQuery)
}

func require(m *auth.Manager, permission string, tokenOf func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tok := tokenOf(r)
			if tok == "" {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "login required")
				return
			}
			claims, err := m.Verify(tok)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token")
				return
			}
			if permission != "" && !HasPerm(claims.Perms, permission) {
				httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "missing permission "+permission)
				return
			}
			next.ServeHTTP(w, WithClaims(r, claims))
		})
	}
}

// RequirePortal authenticates and asserts the caller IS a tenant user
// (tenant_id non-empty). Tenant users only ever reach the portal plane.
func RequirePortal(m *auth.Manager) func(http.Handler) http.Handler {
	return RequirePortalToken(m, auth.BearerFrom)
}

// RequirePortalToken is RequirePortal with a custom token extractor
// (BearerOrQuery for WebSocket streams).
func RequirePortalToken(m *auth.Manager, tokenOf func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tok := tokenOf(r)
			if tok == "" {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "login required")
				return
			}
			claims, err := m.Verify(tok)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token")
				return
			}
			if claims.TenantID == "" {
				httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "ops users must use the ops plane")
				return
			}
			next.ServeHTTP(w, WithClaims(r, claims))
		})
	}
}

// HasPerm supports the exact code and the module wildcard
// "ops.accounts.*" (super_admin seeding relies on the full "*").
// Exported: the server handlers (task type gating) share this exact
// check — it used to be duplicated verbatim as server.hasPermCode.
func HasPerm(perms []string, want string) bool {
	for _, p := range perms {
		if p == want || p == "*" {
			return true
		}
	}
	return false
}
