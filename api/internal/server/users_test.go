// Write-time tenant_id validation (R2): console_users.tenant_id is
// free text, so create/update reconcile it against core's tenant
// registry. Unknown tenant → 400 TENANT_NOT_FOUND; core unable to
// answer → 503 CORE_UNAVAILABLE (fail-closed: an unverifiable tenant
// is never bound); empty tenant_id (ops user) skips the lookup.
package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const tenantsListBody = `{"items":[{"id":"t-acme","name":"acme","currency":"CNY"}],"count":1}`

// newTenantCore serves GET /v1/admin/tenants and counts the lookups.
func newTenantCore(t *testing.T) (*httptest.Server, *int32) {
	t.Helper()
	var tenantHits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/admin/tenants" {
			atomic.AddInt32(&tenantHits, 1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(tenantsListBody))
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	return srv, &tenantHits
}

func errCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("bad error envelope %q: %v", rec.Body.String(), err)
	}
	return env.Error.Code
}

func TestUserCreateValidatesTenantAgainstCore(t *testing.T) {
	coreSrv, tenantHits := newTenantCore(t)
	defer coreSrv.Close()

	app, _ := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	// Known tenant → created.
	rec := postJSON(h, "/api/v1/users", tok,
		`{"username":"ops1","password":"longenough1","roles":["finance"],"tenant_id":"t-acme"}`)
	if rec.Code != 201 {
		t.Fatalf("known tenant = %d %s, want 201", rec.Code, rec.Body.String())
	}

	// Unknown tenant → 400 TENANT_NOT_FOUND.
	rec = postJSON(h, "/api/v1/users", tok,
		`{"username":"ops2","password":"longenough1","roles":["finance"],"tenant_id":"t-ghost"}`)
	if rec.Code != 400 {
		t.Fatalf("unknown tenant = %d %s, want 400", rec.Code, rec.Body.String())
	}
	if code := errCode(t, rec); code != "TENANT_NOT_FOUND" {
		t.Fatalf("error code = %s, want TENANT_NOT_FOUND", code)
	}

	// Empty tenant_id (ops user) → created WITHOUT consulting core.
	before := atomic.LoadInt32(tenantHits)
	rec = postJSON(h, "/api/v1/users", tok,
		`{"username":"ops3","password":"longenough1","roles":["finance"]}`)
	if rec.Code != 201 {
		t.Fatalf("empty tenant = %d %s, want 201", rec.Code, rec.Body.String())
	}
	if after := atomic.LoadInt32(tenantHits); after != before {
		t.Fatalf("empty tenant_id triggered %d core lookups, want 0", after-before)
	}
}

func TestUserUpdateValidatesTenantAgainstCore(t *testing.T) {
	coreSrv, _ := newTenantCore(t)
	defer coreSrv.Close()

	app, _ := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	rec := putJSON(h, "/api/v1/users/u-fin", tok, `{"tenant_id":"t-ghost"}`)
	if rec.Code != 400 || errCode(t, rec) != "TENANT_NOT_FOUND" {
		t.Fatalf("update to unknown tenant = %d %s, want 400 TENANT_NOT_FOUND", rec.Code, rec.Body.String())
	}

	rec = putJSON(h, "/api/v1/users/u-fin", tok, `{"tenant_id":"t-acme"}`)
	if rec.Code != 200 {
		t.Fatalf("update to known tenant = %d %s, want 200", rec.Code, rec.Body.String())
	}

	// Clearing the binding (ops demotion) needs no lookup.
	rec = putJSON(h, "/api/v1/users/u-fin", tok, `{"tenant_id":""}`)
	if rec.Code != 200 {
		t.Fatalf("clear tenant = %d %s, want 200", rec.Code, rec.Body.String())
	}
}

// Fail-closed: core cannot answer (transport failure OR a non-2xx /
// unreadable tenant list) → the binding is refused with 503
// CORE_UNAVAILABLE, never silently accepted.
func TestUserTenantValidationFailsClosed(t *testing.T) {
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	dead.Close()

	app, _ := newTestApp(t, dead)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	rec := postJSON(h, "/api/v1/users", tok,
		`{"username":"ops4","password":"longenough1","roles":["finance"],"tenant_id":"t-acme"}`)
	if rec.Code != 503 {
		t.Fatalf("dead core = %d %s, want 503", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "CORE_UNAVAILABLE") {
		t.Fatalf("envelope missing CORE_UNAVAILABLE: %s", rec.Body.String())
	}

	// Core alive but the tenant list endpoint errors → still fail-closed.
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		_, _ = w.Write([]byte(`{"error":{"code":"INTERNAL","message":"boom"}}`))
	}))
	defer broken.Close()

	app2, _ := newTestApp(t, broken)
	h2 := app2.Routes()
	tok2 := loginToken(t, h2, "admin", "admin-pass-123")
	rec = postJSON(h2, "/api/v1/users", tok2,
		`{"username":"ops5","password":"longenough1","roles":["finance"],"tenant_id":"t-acme"}`)
	if rec.Code != 503 {
		t.Fatalf("broken tenant list = %d %s, want 503", rec.Code, rec.Body.String())
	}
}
