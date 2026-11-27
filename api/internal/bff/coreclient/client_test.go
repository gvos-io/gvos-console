package coreclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDoAttachesAuthAndRequestID(t *testing.T) {
	var gotAuth, gotRID, gotUA, gotIdem, gotTenant string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotRID = r.Header.Get("X-Request-Id")
		gotUA = r.Header.Get("User-Agent")
		gotIdem = r.Header.Get("Idempotency-Key")
		gotTenant = r.Header.Get("X-GVOS-Tenant")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := New(srv.URL, "gvos_testkey", 0)
	resp, err := c.Do(context.Background(), http.MethodPost, "/v1/admin/accounts/{id}/topup",
		[]byte(`{"delta":10}`), "rid-1", "idem-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != 200 {
		t.Fatalf("status %d", resp.Status)
	}
	if gotAuth != "Bearer gvos_testkey" {
		t.Fatalf("auth header: %s", gotAuth)
	}
	if gotRID != "rid-1" || gotIdem != "idem-1" {
		t.Fatalf("rid/idem: %s / %s", gotRID, gotIdem)
	}
	if gotUA == "" || gotUA[:5] != "gvos-" {
		t.Fatalf("user-agent: %s", gotUA)
	}
	if gotTenant != "" {
		t.Fatalf("X-GVOS-Tenant on an unscoped call: %q", gotTenant)
	}

	// The tenant header rides only when named (the portal plane).
	resp, err = c.DoAsTenant(context.Background(), http.MethodGet, "/v1/tenant/cdrs", nil, "rid-2", "", "tenant-42")
	if err != nil || resp.Status != 200 {
		t.Fatalf("DoAsTenant: status %d err %v", resp.Status, err)
	}
	if gotTenant != "tenant-42" {
		t.Fatalf("X-GVOS-Tenant = %q, want tenant-42", gotTenant)
	}
}

func TestCoreErrorDecoded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":{"code":"IDEMPOTENCY_CONFLICT","message":"same key, different body"}}`))
	}))
	defer srv.Close()

	c := New(srv.URL, "k", 0)
	_, err := c.Do(context.Background(), http.MethodPost, "/x", nil, "", "", "")
	ce, ok := err.(*CoreError)
	if !ok {
		t.Fatalf("expected CoreError, got %v", err)
	}
	if ce.Status != 409 || ce.Code != "IDEMPOTENCY_CONFLICT" {
		t.Fatalf("decoded wrong: %+v", ce)
	}
}

func TestTransportFailureSurfaces(t *testing.T) {
	// Closed server → connection refused.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.Close()
	c := New(srv.URL, "k", 0)
	if _, err := c.Do(context.Background(), http.MethodGet, "/v1/stats", nil, "", "", ""); err == nil {
		t.Fatal("transport failure not surfaced")
	}
}
