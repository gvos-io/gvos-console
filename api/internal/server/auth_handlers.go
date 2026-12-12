// Auth handlers: login / logout / me / refresh (FR-PLAT-003 + M3).
package server

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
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

// Login verifies credentials, issues the console JWT + refresh token,
// and audits both outcomes (auth.login / auth.login_failed).
func (a *App) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Username == "" || req.Password == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "username and password required")
		return
	}

	ip := a.clientIP(r)
	if a.sessions != nil && a.sessions.IsLocked(ip, req.Username) {
		a.audit.Log(r, audit.Entry{
			Actor:  audit.Actor{Username: req.Username},
			Action: "auth.login_failed", ResourceType: "auth",
			Success: false, ErrorCode: "LOCKED",
		})
		httpx.Error(w, http.StatusTooManyRequests, "LOCKED", "too many failed attempts; try again later")
		return
	}

	u, err := a.st.UserByUsername(r.Context(), req.Username)
	fail := func(code, msg string) {
		if a.sessions != nil {
			a.sessions.RecordFail(ip, req.Username)
		}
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

	if a.sessions != nil {
		a.sessions.RecordSuccess(ip, req.Username)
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

	refresh := ""
	if a.sessions != nil {
		refresh = a.sessions.IssueRefresh(u.ID, u.Username, u.TenantID, u.Roles, u.Perms)
	}

	if err := a.st.TouchLogin(r.Context(), u.ID); err != nil {
		log.Printf("touch login failed (%s): %v", u.ID, err)
	}

	a.audit.Log(r, audit.Entry{
		Actor:  audit.Actor{UserID: u.ID, Username: u.Username},
		Action: "auth.login", ResourceType: "auth", Success: true,
	})

	out := map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   expiresIn,
		"user":         userDTO(u),
	}
	if refresh != "" {
		out["refresh_token"] = refresh
		out["refresh_expires_in"] = int64(refreshTokenTTL.Seconds())
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// Refresh rotates a refresh token into a new access (+ refresh) pair.
func (a *App) Refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "refresh_token required")
		return
	}
	if a.sessions == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "UNAVAILABLE", "refresh not available")
		return
	}
	rec, ok := a.sessions.ConsumeRefresh(req.RefreshToken)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired refresh token")
		return
	}
	// Re-validate against the store before minting anything: the
	// cached record is up to 7 days old. A disabled (or deleted)
	// operator must not be able to renew, and role/permission changes
	// take effect at the refresh instead of riding the stale cache —
	// this is what makes an admin disable actually revoke access
	// instead of merely pausing new logins.
	u, err := a.st.UserByID(r.Context(), rec.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "user no longer exists")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "user lookup failed")
		return
	}
	if u.Status != "active" {
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "user no longer active")
		return
	}
	claims := &auth.Claims{
		Sub: u.ID, Username: u.Username, TenantID: u.TenantID,
		Roles: u.Roles, Perms: u.Perms, JTI: uuid.NewString(),
	}
	token, expiresIn, err := a.tokens.Issue(claims)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "token issue failed")
		return
	}
	next := a.sessions.IssueRefresh(u.ID, u.Username, u.TenantID, u.Roles, u.Perms)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"access_token":       token,
		"token_type":         "Bearer",
		"expires_in":         expiresIn,
		"refresh_token":      next,
		"refresh_expires_in": int64(refreshTokenTTL.Seconds()),
	})
}

// Logout audits intent and revokes the current JTI (session blacklist).
func (a *App) Logout(w http.ResponseWriter, r *http.Request) {
	if claims := rbac.ClaimsFrom(r); claims != nil {
		if a.sessions != nil {
			until := time.Now().Add(auth.TokenTTL)
			a.sessions.Revoke(claims.JTI, until)
		}
		var body struct {
			RefreshToken string `json:"refresh_token"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.RefreshToken != "" && a.sessions != nil {
			a.sessions.RevokeRefresh(body.RefreshToken)
		}
		a.audit.Log(r, audit.Entry{
			Actor:   audit.Actor{UserID: claims.Sub, Username: claims.Username},
			Action:  "auth.logout",
			Success: true,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// Me returns the current identity (frontend bootstraps menus from it).
func (a *App) Me(w http.ResponseWriter, r *http.Request) {
	claims := rbac.ClaimsFrom(r)
	status, err := a.st.UserStatus(r.Context(), claims.Sub)
	if errors.Is(err, store.ErrNotFound) || (err == nil && status != "active") {
		httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "user no longer active")
		return
	}
	if err != nil {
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

// clientIP returns the source address used for login-lockout buckets.
// X-Forwarded-For is attacker-controlled: trusting it unconditionally
// (the old leftmost-entry behavior) let anyone rotate the header and
// get a fresh lockout bucket per attempt — unlimited password guesses.
// XFF is honoured ONLY when the direct peer is a configured trusted
// proxy (CONSOLE_TRUSTED_PROXIES); the client is then the rightmost
// XFF entry that is not itself a trusted proxy.
func (a *App) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if len(a.trustedProxies) == 0 || !hostInNets(host, a.trustedProxies) {
		return host
	}
	xff := r.Header.Get("X-Forwarded-For")
	if xff == "" {
		return host
	}
	parts := strings.Split(xff, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		cand := strings.TrimSpace(parts[i])
		if cand == "" || hostInNets(cand, a.trustedProxies) {
			continue
		}
		return cand
	}
	return host // every entry is a proxy: the peer is the best identity left
}

func hostInNets(host string, nets []*net.IPNet) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, n := range nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}
