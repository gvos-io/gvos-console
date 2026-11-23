// Auth handlers: login / logout / me (FR-PLAT-003).
package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/auth"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/rbac"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login verifies credentials, issues the console JWT, and audits
// both outcomes (auth.login / auth.login_failed).
func (a *App) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Username == "" || req.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "username and password required")
		return
	}

	u, err := a.st.UserByUsername(r.Context(), req.Username)
	fail := func(code, msg string) {
		a.audit.Log(r, audit.Entry{
			Actor:  audit.Actor{Username: req.Username},
			Action: "auth.login_failed", ResourceType: "auth",
			Success: false, ErrorCode: code,
		})
		httpx.Error(w, http.StatusUnauthorized, code, msg)
	}

	// Timing guard: user-not-found must cost the same argon2id work as
	// a real check, or response latency enumerates valid usernames.
	if errors.Is(err, store.ErrNotFound) {
		auth.CheckPassword(req.Password, auth.DummyHash())
		fail("UNAUTHORIZED", "invalid credentials")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "user lookup failed")
		return
	}
	if u.Status != "active" {
		auth.CheckPassword(req.Password, auth.DummyHash())
		fail("FORBIDDEN", "account disabled")
		return
	}
	if !auth.CheckPassword(req.Password, u.PasswordHash) {
		fail("UNAUTHORIZED", "invalid credentials")
		return
	}

	claims := &auth.Claims{
		Sub:      u.ID,
		Username: u.Username,
		TenantID: u.TenantID,
		Roles:    u.Roles,
		Perms:    u.Perms,
		JTI:      uuid.NewString(),
	}
	token, expiresIn, err := a.tokens.Issue(claims)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "token issue failed")
		return
	}

	if err := a.st.TouchLogin(r.Context(), u.ID); err != nil {
		log.Printf("touch login failed (%s): %v", u.ID, err)
	}

	a.audit.Log(r, audit.Entry{
		Actor: audit.Actor{UserID: u.ID, Username: u.Username},
		Action: "auth.login", ResourceType: "auth", Success: true,
	})

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   expiresIn,
		"user":         userDTO(u),
	})
}

// Logout is a stateless JWT best-effort event (server-side revocation
// is the P1 session blacklist; audit still records intent).
func (a *App) Logout(w http.ResponseWriter, r *http.Request) {
	if claims := rbac.ClaimsFrom(r); claims != nil {
		a.audit.Log(r, audit.Entry{
			Actor:   audit.Actor{UserID: claims.Sub, Username: claims.Username},
			Action:  "auth.logout",
			Success: true,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// Me returns the current identity (frontend bootstraps menus from it).
// Claims already carry the identity; the DB is consulted only to
// catch mid-session deletions/disablement — one cheap status probe,
// not the full roles+perms fan-out.
func (a *App) Me(w http.ResponseWriter, r *http.Request) {
	claims := rbac.ClaimsFrom(r)
	status, err := a.st.UserStatus(r.Context(), claims.Sub)
	if errors.Is(err, store.ErrNotFound) || (err == nil && status != "active") {
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "user no longer active")
		return
	}
	if err != nil {
		// DB hiccup: fall back to claims rather than hard-failing the UI.
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": map[string]any{
			"id": claims.Sub, "username": claims.Username,
			"display_name": claims.Username, "roles": orEmpty(claims.Roles),
			"perms": orEmpty(claims.Perms), "status": "active",
		}})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": map[string]any{
		"id": claims.Sub, "username": claims.Username,
		"display_name": claims.Username, "roles": orEmpty(claims.Roles),
		"perms": orEmpty(claims.Perms), "status": status,
	}})
}

func userDTO(u *store.User) map[string]any {
	dto := map[string]any{
		"id":           u.ID,
		"username":     u.Username,
		"display_name": u.DisplayName,
		"roles":        orEmpty(u.Roles),
		"perms":        orEmpty(u.Perms),
		"status":       u.Status,
	}
	if u.TenantID != "" {
		dto["tenant_id"] = u.TenantID
	}
	return dto
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

var _ = time.Now
