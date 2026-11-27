// Session hardening (M3 + multi-replica): login lockout, JTI revocation,
// refresh tokens. Backed by in-memory maps or Redis (REDIS_URL).
package server

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	loginFailLimit  = 5
	loginFailWindow = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour

	redisKeyLogin   = "gvos:console:login:fail:" // + ip + ":" + user
	redisKeySession = "gvos:console:session:"    // + jti
	redisKeyRefresh = "gvos:console:refresh:"    // + token
)

type refreshRec struct {
	UserID   string   `json:"user_id"`
	Username string   `json:"username"`
	TenantID string   `json:"tenant_id"`
	Roles    []string `json:"roles"`
	Perms    []string `json:"perms"`
	Expires  int64    `json:"expires"` // unix
}

// SessionGate is the auth session surface used by handlers.
type SessionGate interface {
	IsLocked(ip, user string) bool
	RecordFail(ip, user string)
	RecordSuccess(ip, user string)
	Revoke(jti string, until time.Time)
	IsRevoked(jti string) bool
	IssueRefresh(userID, username, tenantID string, roles, perms []string) string
	ConsumeRefresh(tok string) (*refreshRec, bool)
	RevokeRefresh(tok string)
	Backend() string // "memory" | "redis"
}

func newSessionGate(redisURL string) SessionGate {
	if redisURL == "" {
		return newMemSessionGate()
	}
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Printf("REDIS_URL invalid (%v); session gate falls back to memory", err)
		return newMemSessionGate()
	}
	rdb := redis.NewClient(opt)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("redis unreachable (%v); session gate falls back to memory", err)
		_ = rdb.Close()
		return newMemSessionGate()
	}
	log.Printf("session gate using redis")
	return &redisSessionGate{rdb: rdb}
}

// ---------------------------------------------------------------------------
// Memory backend (single-instance / REDIS_URL empty)

type loginBucket struct {
	fails  int
	until  time.Time
	window time.Time
}

type memSessionGate struct {
	mu      sync.Mutex
	login   map[string]*loginBucket
	revoked map[string]time.Time
	refresh map[string]*refreshRec
}

func newMemSessionGate() *memSessionGate {
	return &memSessionGate{
		login:   map[string]*loginBucket{},
		revoked: map[string]time.Time{},
		refresh: map[string]*refreshRec{},
	}
}

func (g *memSessionGate) Backend() string { return "memory" }

func (g *memSessionGate) loginKey(ip, user string) string { return ip + "|" + user }

func (g *memSessionGate) IsLocked(ip, user string) bool {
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

func (g *memSessionGate) RecordFail(ip, user string) {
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

func (g *memSessionGate) RecordSuccess(ip, user string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.login, g.loginKey(ip, user))
}

func (g *memSessionGate) Revoke(jti string, until time.Time) {
	if jti == "" {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.revoked[jti] = until
	now := time.Now()
	for id, exp := range g.revoked {
		if now.After(exp) {
			delete(g.revoked, id)
		}
	}
}

func (g *memSessionGate) IsRevoked(jti string) bool {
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

func (g *memSessionGate) IssueRefresh(userID, username, tenantID string, roles, perms []string) string {
	tok := uuid.NewString() + uuid.NewString()
	g.mu.Lock()
	defer g.mu.Unlock()
	g.refresh[tok] = &refreshRec{
		UserID: userID, Username: username, TenantID: tenantID,
		Roles: append([]string{}, roles...), Perms: append([]string{}, perms...),
		Expires: time.Now().Add(refreshTokenTTL).Unix(),
	}
	return tok
}

func (g *memSessionGate) ConsumeRefresh(tok string) (*refreshRec, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	rec, ok := g.refresh[tok]
	if !ok || time.Now().Unix() > rec.Expires {
		if ok {
			delete(g.refresh, tok)
		}
		return nil, false
	}
	delete(g.refresh, tok)
	cp := *rec
	return &cp, true
}

func (g *memSessionGate) RevokeRefresh(tok string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.refresh, tok)
}

// ---------------------------------------------------------------------------
// Redis backend (multi-replica)

type redisSessionGate struct {
	rdb *redis.Client
}

func (g *redisSessionGate) Backend() string { return "redis" }

func (g *redisSessionGate) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 2*time.Second)
}

func (g *redisSessionGate) failKey(ip, user string) string {
	return redisKeyLogin + ip + ":" + user
}

func (g *redisSessionGate) IsLocked(ip, user string) bool {
	ctx, cancel := g.ctx()
	defer cancel()
	n, err := g.rdb.Get(ctx, g.failKey(ip, user)).Int()
	if err != nil {
		return false
	}
	return n >= loginFailLimit
}

func (g *redisSessionGate) RecordFail(ip, user string) {
	ctx, cancel := g.ctx()
	defer cancel()
	k := g.failKey(ip, user)
	n, err := g.rdb.Incr(ctx, k).Result()
	if err != nil {
		return
	}
	if n == 1 {
		_ = g.rdb.Expire(ctx, k, loginFailWindow).Err()
	}
}

func (g *redisSessionGate) RecordSuccess(ip, user string) {
	ctx, cancel := g.ctx()
	defer cancel()
	_ = g.rdb.Del(ctx, g.failKey(ip, user)).Err()
}

func (g *redisSessionGate) Revoke(jti string, until time.Time) {
	if jti == "" {
		return
	}
	ctx, cancel := g.ctx()
	defer cancel()
	ttl := time.Until(until)
	if ttl <= 0 {
		return
	}
	_ = g.rdb.Set(ctx, redisKeySession+jti, "1", ttl).Err()
}

func (g *redisSessionGate) IsRevoked(jti string) bool {
	if jti == "" {
		return false
	}
	ctx, cancel := g.ctx()
	defer cancel()
	n, err := g.rdb.Exists(ctx, redisKeySession+jti).Result()
	return err == nil && n > 0
}

func (g *redisSessionGate) IssueRefresh(userID, username, tenantID string, roles, perms []string) string {
	tok := uuid.NewString() + uuid.NewString()
	rec := refreshRec{
		UserID: userID, Username: username, TenantID: tenantID,
		Roles: append([]string{}, roles...), Perms: append([]string{}, perms...),
		Expires: time.Now().Add(refreshTokenTTL).Unix(),
	}
	b, _ := json.Marshal(rec)
	ctx, cancel := g.ctx()
	defer cancel()
	_ = g.rdb.Set(ctx, redisKeyRefresh+tok, b, refreshTokenTTL).Err()
	return tok
}

func (g *redisSessionGate) ConsumeRefresh(tok string) (*refreshRec, bool) {
	ctx, cancel := g.ctx()
	defer cancel()
	key := redisKeyRefresh + tok
	// Atomic get+delete when available; else GET then DEL.
	val, err := g.rdb.GetDel(ctx, key).Result()
	if err == redis.Nil {
		return nil, false
	}
	if err != nil {
		// Older Redis without GETDEL.
		val, err = g.rdb.Get(ctx, key).Result()
		if err != nil {
			return nil, false
		}
		_ = g.rdb.Del(ctx, key).Err()
	}
	var rec refreshRec
	if json.Unmarshal([]byte(val), &rec) != nil {
		return nil, false
	}
	if time.Now().Unix() > rec.Expires {
		return nil, false
	}
	return &rec, true
}

func (g *redisSessionGate) RevokeRefresh(tok string) {
	ctx, cancel := g.ctx()
	defer cancel()
	_ = g.rdb.Del(ctx, redisKeyRefresh+tok).Err()
}
