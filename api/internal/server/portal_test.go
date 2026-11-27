package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gvos-io/gvos-console/api/internal/auth"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

// The portal plane must carry the console user's tenant to core
// (X-GVOS-Tenant): core's admin key then acts FOR that tenant. Every
// portal user used to see whatever tenant the one configured key was
// bound to — for an admin key, nothing useful at all.
func TestPortalForwardsTheUsersTenant(t *testing.T) {
	var gotTenant, gotPath, gotAuth string
	coreSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTenant = r.Header.Get("X-GVOS-Tenant")
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"tenant_id":"tenant-a","cdrs":[]}`))
	}))
	defer coreSrv.Close()

	app, fs := newTestApp(t, coreSrv)
	hash, err := auth.HashPassword("tenant-pass-123")
	if err != nil {
		t.Fatal(err)
	}
	fs.users["tenantuser"] = &store.User{ID: "u-ten", Username: "tenantuser", PasswordHash: hash,
		Status: "active", Roles: []string{"tenant"}, Perms: []string{}, TenantID: "tenant-a"}
	fs.users["tenantb"] = &store.User{ID: "u-tenb", Username: "tenantb", PasswordHash: hash,
		Status: "active", Roles: []string{"tenant"}, Perms: []string{}, TenantID: "tenant-b"}

	h := app.Routes()
	ta := loginToken(t, h, "tenantuser", "tenant-pass-123")
	tb := loginToken(t, h, "tenantb", "tenant-pass-123")

	rec := get(h, "/api/v1/portal/cdrs", ta)
	if rec.Code != 200 {
		t.Fatalf("tenant-a cdrs: code = %d body = %s", rec.Code, rec.Body.String())
	}
	if gotTenant != "tenant-a" {
		t.Errorf("X-GVOS-Tenant = %q, want tenant-a (the user's own)", gotTenant)
	}
	if gotPath != "/v1/tenant/cdrs" {
		t.Errorf("core path = %q, want /v1/tenant/cdrs", gotPath)
	}
	if gotAuth != "Bearer gvos_test" {
		t.Errorf("Authorization = %q, want the configured core key", gotAuth)
	}

	rec = get(h, "/api/v1/portal/dashboard/stats", tb)
	if rec.Code != 200 {
		t.Fatalf("tenant-b stats: code = %d", rec.Code)
	}
	if gotTenant != "tenant-b" {
		t.Errorf("X-GVOS-Tenant = %q after tenant-b's call, want tenant-b", gotTenant)
	}
	if gotPath != "/v1/tenant/stats" {
		t.Errorf("core path = %q, want /v1/tenant/stats (the dashboard rewrite)", gotPath)
	}
}
