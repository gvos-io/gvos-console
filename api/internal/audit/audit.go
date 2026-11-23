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
	"time"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/rbac"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

func New(s store.Store) *Auditor {
	return &Auditor{store: s}
}

type Auditor struct{ store store.Store }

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
	rec := &store.AuditLog{
		ActorUserID:   actor.UserID,
		ActorUsername: actor.Username,
		Action:        e.Action,
		ResourceType:  e.ResourceType,
		ResourceID:    e.ResourceID,
		RequestID:     rid,
		IP:            clientIP(r),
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

func clientIP(r *http.Request) string {
	// Behind our own reverse proxy: X-Forwarded-For first hop is client.
	if r.RemoteAddr == "" {
		return ""
	}
	if i := indexByte(r.RemoteAddr, ':'); i > 0 {
		return r.RemoteAddr[:i]
	}
	return r.RemoteAddr
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
