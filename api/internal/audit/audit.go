// Package audit: write-path audit logging (FR-PLAT-005). Handlers
// call Audit after the business outcome is known; failures log but
// never fail the user's request.
package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/rbac"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

func New(s store.Store) *Auditor {
	return &Auditor{store: s}
}

type Auditor struct {
	store store.Store
	// ipOf resolves the client IP with the app-level trusted-proxy
	// policy (injected via SetIPResolver). nil falls back to
	// remoteAddrOnly.
	ipOf func(*http.Request) string
}

// SetIPResolver injects the app-level client-IP resolver so audit
// records attribute the same IP the login-lockout buckets use
// (server.App.clientIP: X-Forwarded-For honoured only from configured
// trusted proxies). Without it, audit IP and lockout IP disagree
// behind a reverse proxy.
func (a *Auditor) SetIPResolver(f func(*http.Request) string) { a.ipOf = f }

// Actor identifies who acted (empty = pre-auth events like login).
type Actor struct {
	UserID   string
	Username string
}

// Entry is one audit event.
type Entry struct {
	Actor         Actor
	Action        string // data-structures §5 action enum
	ResourceType  string
	ResourceID    string
	IP            string
	UserAgent     string
	Success       bool
	ErrorCode     string
	PayloadDigest string
}

// FromRequest resolves the actor from verified claims (exported for
// handlers that need the pair outside Entry building).
func FromRequest(r *http.Request) Actor {
	claims := rbac.ClaimsFrom(r)
	if claims == nil {
		return Actor{}
	}
	return Actor{UserID: claims.Sub, Username: claims.Username}
}

// Digest hashes a request body for the audit record (never raw —
// bodies may contain secrets like key material or passwords).
func Digest(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// Log writes one entry asynchronously (bounded wait; PG is local).
func (a *Auditor) Log(r *http.Request, e Entry) {
	rid := httpx.RequestIDFrom(r.Context())
	actor := e.Actor
	// Fill gaps from the request's claims — never overwrite what the
	// caller explicitly provided (e.g. login failures name the
	// attempted username even though no claims exist).
	if claims := rbac.ClaimsFrom(r); claims != nil {
		if actor.UserID == "" {
			actor.UserID = claims.Sub
		}
		if actor.Username == "" {
			actor.Username = claims.Username
		}
	}
	ip := remoteAddrOnly(r)
	if a.ipOf != nil {
		ip = a.ipOf(r)
	}
	rec := &store.AuditLog{
		ActorUserID:   actor.UserID,
		ActorUsername: actor.Username,
		Action:        e.Action,
		ResourceType:  e.ResourceType,
		ResourceID:    e.ResourceID,
		RequestID:     rid,
		IP:            ip,
		UserAgent:     truncate(r.UserAgent(), 512),
		Success:       e.Success,
		ErrorCode:     e.ErrorCode,
		PayloadDigest: truncate(e.PayloadDigest, 128),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := a.store.InsertAudit(ctx, rec); err != nil {
		log.Printf("audit write failed (action=%s rid=%s): %v", e.Action, rid, err)
	}
}

// remoteAddrOnly returns the direct peer address (port stripped) with
// NO X-Forwarded-For handling. Fallback only: when the app injects its
// resolver (SetIPResolver) the audit record uses the same trusted-proxy
// client IP as login lockout. Named explicitly because the old name
// (clientIP) collided with — and behaved differently from —
// server.App.clientIP.
func remoteAddrOnly(r *http.Request) string {
	if r.RemoteAddr == "" {
		return ""
	}
	if i := strings.IndexByte(r.RemoteAddr, ':'); i > 0 {
		return r.RemoteAddr[:i]
	}
	return r.RemoteAddr
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
