package server

import (
	"testing"
	"time"
)

func TestLoginLockout(t *testing.T) {
	g := newMemSessionGate()
	ip, user := "1.2.3.4", "alice"
	for i := 0; i < loginFailLimit-1; i++ {
		g.RecordFail(ip, user)
		if g.IsLocked(ip, user) {
			t.Fatalf("locked too early at fail %d", i+1)
		}
	}
	g.RecordFail(ip, user)
	if !g.IsLocked(ip, user) {
		t.Fatal("expected lock after threshold")
	}
	g.RecordSuccess(ip, user)
	if g.IsLocked(ip, user) {
		t.Fatal("success should clear lock")
	}
}

func TestRefreshRotateAndRevokeJTI(t *testing.T) {
	g := newMemSessionGate()
	tok := g.IssueRefresh("u1", "alice", "", []string{"finance"}, []string{"ops.accounts.topup"})
	rec, ok := g.ConsumeRefresh(tok)
	if !ok || rec.UserID != "u1" {
		t.Fatalf("consume failed: %+v", rec)
	}
	if _, ok := g.ConsumeRefresh(tok); ok {
		t.Fatal("refresh must rotate (one-time)")
	}
	g.Revoke("jti-1", time.Now().Add(time.Hour))
	if !g.IsRevoked("jti-1") {
		t.Fatal("jti should be revoked")
	}
}

func TestNewSessionGateFallsBackWithoutRedis(t *testing.T) {
	g := newSessionGate("")
	if g.Backend() != "memory" {
		t.Fatalf("backend=%s", g.Backend())
	}
	g2 := newSessionGate("redis://127.0.0.1:1") // unreachable → memory
	if g2.Backend() != "memory" {
		t.Fatalf("unreachable redis should fall back, got %s", g2.Backend())
	}
}
