// In-process session hardening (M3): login lockout, JTI revocation,
// refresh tokens. Single-instance safe; multi-replica deployments
// should back these with Redis (data-model §5) — the API surface stays.
package server

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	loginFailLimit   = 5
	loginFailWindow  = 15 * time.Minute
	refreshTokenTTL  = 7 * 24 * time.Hour
)

type loginBucket struct {
	fails  int
	until  time.Time // lock expiry when fails >= limit
	window time.Time // first fail in current window
}

type refreshRec struct {
	userID    string
	username  string
	tenantID  string
	roles     []string
	perms     []string
	expires   time.Time
	revoked   bool
}

type sessionGate struct {
	mu       sync.Mutex
	login    map[string]*loginBucket // key = ip+"|"+username
	revoked  map[string]time.Time    // jti → expiry
	refresh  map[string]*refreshRec  // refresh token → record
}

func newSessionGate() *sessionGate {
	return &sessionGate{
		login:   map[string]*loginBucket{},
		revoked: map[string]time.Time{},
		refresh: map[string]*refreshRec{},
	}
}

func (g *sessionGate) loginKey(ip, user string) string { return ip + "|" + user }

func (g *sessionGate) IsLocked(ip, user string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	b := g.login[g.loginKey(ip, user)]
	if b == nil {
		return false
	}
	if !b.until.IsZero() && time.Now().Before(b.until) {
		return true
	}
	if !b.until.IsZero() && time.Now().After(b.until) {
		delete(g.login, g.loginKey(ip, user))
	}
	return false
}

func (g *sessionGate) RecordFail(ip, user string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	k := g.loginKey(ip, user)
	b := g.login[k]
	now := time.Now()
	if b == nil || now.Sub(b.window) > loginFailWindow {
		b = &loginBucket{window: now}
		g.login[k] = b
	}
	b.fails++
	if b.fails >= loginFailLimit {
		b.until = now.Add(loginFailWindow)
	}
}

func (g *sessionGate) RecordSuccess(ip, user string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.login, g.loginKey(ip, user))
}

func (g *sessionGate) Revoke(jti string, until time.Time) {
	if jti == "" {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.revoked[jti] = until
	g.gcLocked(time.Now())
}

func (g *sessionGate) IsRevoked(jti string) bool {
	if jti == "" {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	exp, ok := g.revoked[jti]
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		delete(g.revoked, jti)
		return false
	}
	return true
}

func (g *sessionGate) IssueRefresh(userID, username, tenantID string, roles, perms []string) string {
	tok := uuid.NewString() + uuid.NewString()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.refresh[tok] = &refreshRec{
		userID: userID, username: username, tenantID: tenantID,
		roles: append([]string{}, roles...), perms: append([]string{}, perms...),
		expires: time.Now().Add(refreshTokenTTL),
	}
	return tok
}

func (g *sessionGate) ConsumeRefresh(tok string) (*refreshRec, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	rec, ok := g.refresh[tok]
	if !ok || rec.revoked || time.Now().After(rec.expires) {
		if ok {
			delete(g.refresh, tok)
		}
		return nil, false
	}
	// Rotate: invalidate old.
	rec.revoked = true
	delete(g.refresh, tok)
	cp := *rec
	return &cp, true
}

func (g *sessionGate) RevokeRefresh(tok string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if rec, ok := g.refresh[tok]; ok {
		rec.revoked = true
		delete(g.refresh, tok)
	}
}

func (g *sessionGate) gcLocked(now time.Time) {
	for jti, exp := range g.revoked {
		if now.After(exp) {
			delete(g.revoked, jti)
		}
	}
}
