package rbac

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gvos-io/gvos-console/api/internal/auth"
)

func newTestManager() *auth.Manager {
	return auth.NewManager("0123456789abcdef0123456789abcdef")
}

func token(t *testing.T, m *auth.Manager, tenantID string, perms []string) string {
	t.Helper()
	tok, _, err := m.Issue(&auth.Claims{
		Sub: "u1", Username: "alice", TenantID: tenantID, Perms: perms, JTI: "j1",
	})
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func do(t *testing.T, h http.Handler, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", "/x", nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func ok200() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }
}

func TestRequireRejectsNoToken(t *testing.T) {
	m := newTestManager()
	rec := do(t, Require(m, "ops.accounts.read")(ok200()), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestRequireRejectsWrongPermission(t *testing.T) {
	m := newTestManager()
	tok := token(t, m, "", []string{"ops.cdr.read"})
	rec := do(t, Require(m, "ops.accounts.write")(ok200()), tok)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestRequireAcceptsExactAndWildcard(t *testing.T) {
	m := newTestManager()

	tok := token(t, m, "", []string{"ops.accounts.write"})
	if rec := do(t, Require(m, "ops.accounts.write")(ok200()), tok); rec.Code != 200 {
		t.Fatalf("exact perm denied: %d", rec.Code)
	}

	super := token(t, m, "", []string{"*"})
	if rec := do(t, Require(m, "ops.keys.write")(ok200()), super); rec.Code != 200 {
		t.Fatalf("wildcard denied: %d", rec.Code)
	}
}

func TestRequirePortalRejectsOpsUser(t *testing.T) {
	m := newTestManager()
	tok := token(t, m, "", []string{"ops.dashboard.read"})
	rec := do(t, RequirePortal(m)(ok200()), tok)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("ops user accepted on portal plane: %d", rec.Code)
	}
}

func TestRequirePortalAcceptsTenantUser(t *testing.T) {
	m := newTestManager()
	// Perms are irrelevant on the portal plane — the guard only asserts
	// tenant_id (the portal.* permission codes were dropped as dead).
	tok := token(t, m, "t-42", nil)
	rec := do(t, RequirePortal(m)(ok200()), tok)
	if rec.Code != 200 {
		t.Fatalf("tenant user rejected: %d", rec.Code)
	}
}
