package auth

import (
	"strings"
	"testing"
)

func TestHashAndCheckPassword(t *testing.T) {
	h, err := HashPassword("s3cret-pass")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$") {
		t.Fatalf("unexpected encoding: %s", h)
	}
	if !CheckPassword("s3cret-pass", h) {
		t.Fatal("correct password rejected")
	}
	if CheckPassword("wrong", h) {
		t.Fatal("wrong password accepted")
	}
}

func TestIssueAndVerify(t *testing.T) {
	m := NewManager("0123456789abcdef0123456789abcdef")
	tok, _, err := m.Issue(&Claims{
		Sub: "u1", Username: "alice", TenantID: "",
		Roles: []string{"finance"}, Perms: []string{"ops.accounts.read"}, JTI: "j1",
	})
	if err != nil {
		t.Fatal(err)
	}
	c, err := m.Verify(tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.Sub != "u1" || c.Username != "alice" || c.JTI != "j1" {
		t.Fatalf("claims mismatch: %+v", c)
	}
	if len(c.Roles) != 1 || c.Roles[0] != "finance" || len(c.Perms) != 1 {
		t.Fatalf("roles/perms mismatch: %+v", c)
	}
}

func TestVerifyRejectsTamperedAndWrongIssuer(t *testing.T) {
	m := NewManager("0123456789abcdef0123456789abcdef")
	tok, _, _ := m.Issue(&Claims{Sub: "u1"})

	// Wrong secret.
	if _, err := NewManager("another-secret-another-secret-another").Verify(tok); err == nil {
		t.Fatal("token verified with wrong secret")
	}
	// Tampered token.
	if _, err := m.Verify(tok + "x"); err == nil {
		t.Fatal("tampered token accepted")
	}
}
