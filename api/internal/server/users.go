// Console user management (FR-SYS-002) and system info (FR-SYS-001).
// Users/roles live in console PG — the only write-plane that does
// NOT go through core.
package server

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/auth"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

// UserList lists console operators (id, username, roles, status).
func (a *App) UserList(w http.ResponseWriter, r *http.Request) {
	users, err := a.st.ListUsers(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "user list failed")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.CursorPage[map[string]any]{
		Items: users, NextCursor: "",
	})
}

// tenantOK reconciles a console_users.tenant_id against core's
// tenant registry before it is written (the column is free text;
// without this check an operator could be bound to a tenant that
// does not exist and silently see nothing / the wrong scope).
// Fail-closed: if core cannot ANSWER (unreachable, error, unreadable
// list) the binding is refused with 503 CORE_UNAVAILABLE — isolation
// beats availability. Unknown tenant → 400 TENANT_NOT_FOUND.
// Returns true when the tenant exists; otherwise it has already
// written the error response. Empty tenant IDs (ops users) are the
// caller's no-op case and must not reach here.
func (a *App) tenantOK(w http.ResponseWriter, r *http.Request, tenantID string) bool {
	resp, err := a.core.GetJSON(r.Context(), "/v1/admin/tenants",
		httpx.RequestIDFrom(r.Context()))
	if err != nil || resp == nil || resp.Status != http.StatusOK {
		if err == nil {
			err = fmt.Errorf("core tenant list returned %d", resp.Status)
		}
		httpx.CoreUnavailable(w, err)
		return false
	}
	var page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(resp.Body, &page); err != nil {
		httpx.CoreUnavailable(w, fmt.Errorf("core tenant list unreadable: %w", err))
		return false
	}
	for _, t := range page.Items {
		if t.ID == tenantID {
			return true
		}
	}
	httpx.Error(w, http.StatusBadRequest, "TENANT_NOT_FOUND",
		"tenant does not exist in core: "+tenantID)
	return false
}

// UserCreate creates an operator with a role code list.
// POST /api/v1/users {"username","password","display_name","roles":[],"tenant_id"?}
func (a *App) UserCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username    string   `json:"username"`
		Password    string   `json:"password"`
		DisplayName string   `json:"display_name"`
		Email       string   `json:"email"`
		TenantID    string   `json:"tenant_id"`
		Roles       []string `json:"roles"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
		req.Username == "" || len(req.Password) < 8 || len(req.Roles) == 0 {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST",
			"username, password (≥8 chars) and at least one role required")
		return
	}
	// Write-time tenant validation (fail-closed; empty = ops user).
	if req.TenantID != "" && !a.tenantOK(w, r, req.TenantID) {
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "hash failed")
		return
	}

	userID := uuid.NewString()
	if err := a.st.CreateUser(r.Context(), &store.User{
		ID: userID, Username: req.Username, PasswordHash: hash,
		DisplayName: req.DisplayName, Email: req.Email,
		TenantID: req.TenantID, Roles: req.Roles, Status: "active",
	}); err != nil {
		var dup *store.ErrDuplicate
		if errors.As(err, &dup) {
			httpx.Error(w, http.StatusConflict, "CONFLICT", dup.Error())
			return
		}
		if errors.Is(err, store.ErrUnknownRole) {
			httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "create failed")
		return
	}

	a.audit.Log(r, audit.Entry{
		Action: "user.create", ResourceType: "user", ResourceID: userID,
		Success: true,
	})
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"id": userID})
}

// UserUpdate patches display name / status / roles.
// PUT /api/v1/users/{id}
func (a *App) UserUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		DisplayName *string  `json:"display_name"`
		Status      *string  `json:"status"`
		Roles       []string `json:"roles"`
		TenantID    *string  `json:"tenant_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || id == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "bad body")
		return
	}
	if req.Status != nil && *req.Status != "active" && *req.Status != "disabled" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "status must be active|disabled")
		return
	}
	// Re-binding a tenant goes through the same fail-closed check as
	// create; clearing the binding ("") is an ops-user demotion to
	// no tenant and needs no core lookup.
	if req.TenantID != nil && *req.TenantID != "" && !a.tenantOK(w, r, *req.TenantID) {
		return
	}
	if err := a.st.UpdateUser(r.Context(), id, req.DisplayName, req.Status,
		req.Roles, req.TenantID); err != nil {
		if errors.Is(err, store.ErrUnknownRole) {
			httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "update failed")
		return
	}
	// A disable, a role change or a re-tenant must take effect NOW:
	// access tokens live 8h and refresh tokens 7d, so without this a
	// "disabled" operator kept full API access until their tokens aged
	// out, and a demoted one kept the old permissions. The user logs in
	// again with the new state.
	securityRelevant := (req.Status != nil && *req.Status == "disabled") ||
		req.Roles != nil || req.TenantID != nil
	if securityRelevant && a.sessions != nil {
		a.sessions.RevokeUser(id, time.Now().Add(auth.TokenTTL))
		a.sessions.RevokeUserRefresh(id)
	}
	a.audit.Log(r, audit.Entry{
		Action: "user.update", ResourceType: "user", ResourceID: id, Success: true,
	})
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// UserResetPassword issues a temporary password (shown once here).
// POST /api/v1/users/{id}/reset-password
func (a *App) UserResetPassword(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "id required")
		return
	}
	pw := newTempPassword()
	hash, err := auth.HashPassword(pw)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "hash failed")
		return
	}
	if err := a.st.SetPassword(r.Context(), id, hash); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "NOT_FOUND", "no such user")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "set password failed")
		return
	}
	// A password reset is a forced logout: the old credentials may be
	// compromised, so every live session of that user (access AND
	// refresh) dies with the reset.
	if a.sessions != nil {
		a.sessions.RevokeUser(id, time.Now().Add(auth.TokenTTL))
		a.sessions.RevokeUserRefresh(id)
	}
	a.audit.Log(r, audit.Entry{
		Action: "user.reset_password", ResourceType: "user", ResourceID: id, Success: true,
	})
	// One-time display (FR-SYS-002).
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"temp_password": pw})
}

// newTempPassword: 16 hex chars from crypto/rand (8 random bytes;
// same length and [0-9a-f] charset contract as before, but the source
// is genuinely unpredictable — the old value was two UUID strings,
// whose v1/v4 mix still funnels through the uuid package, truncated).
func newTempPassword() string {
	b, err := auth.RandomBytes(8)
	if err != nil {
		panic(err) // crypto/rand failure = process is broken
	}
	return hex.EncodeToString(b)
}

// RoleList lists roles with their permission codes.
func (a *App) RoleList(w http.ResponseWriter, r *http.Request) {
	roles, err := a.st.ListRoles(r.Context())
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "role list failed")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": roles})
}

// SystemInfo (FR-SYS-001): console version + core URL (masked) +
// core health. No secrets.
func (a *App) SystemInfo(w http.ResponseWriter, r *http.Request) {
	coreOK := a.core.Healthy(r.Context())
	sessionBackend := "memory"
	if a.sessions != nil {
		sessionBackend = a.sessions.Backend()
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"console_version":  "0.1.0",
		"core_base_url":    maskURL(a.cfg.CoreBaseURL),
		"core_health":      boolStr(coreOK),
		"session_backend":  sessionBackend,
		"redis_configured": a.cfg.RedisURL != "",
	})
}

func maskURL(u string) string {
	// Keep scheme+host, drop any credentials/query.
	if i := strings.Index(u, "@"); i > 0 {
		if j := strings.Index(u, "://"); j >= 0 && i > j {
			u = u[:j+3] + u[i+1:]
		}
	}
	if i := strings.IndexAny(u, "?#"); i > 0 {
		u = u[:i]
	}
	return u
}
