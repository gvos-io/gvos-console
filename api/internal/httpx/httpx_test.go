package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestErrorEnvelope(t *testing.T) {
	rec := httptest.NewRecorder()
	Error(rec, http.StatusForbidden, "FORBIDDEN", "missing permission ops.keys.write")

	var b ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	if b.Error.Code != "FORBIDDEN" || b.Error.Message == "" {
		t.Fatalf("envelope mismatch: %+v", b)
	}
	if rec.Header().Get("Content-Type") == "" {
		t.Fatal("content-type missing")
	}
}

func TestRequestIDMiddleware(t *testing.T) {
	var seen string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = RequestIDFrom(r.Context())
	}))

	// Assigned when absent.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if seen == "" {
		t.Fatal("request id not assigned")
	}
	// Propagated when present.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("X-Request-Id", "rid-123")
	h.ServeHTTP(rec, req)
	if seen != "rid-123" {
		t.Fatalf("request id not propagated: %s", seen)
	}
	if rec.Header().Get("X-Request-Id") != "rid-123" {
		t.Fatal("request id not echoed")
	}
}

func TestRecoverMiddleware(t *testing.T) {
	rec := httptest.NewRecorder()
	h := Recover(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	var b ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil || b.Error.Code != "INTERNAL" {
		t.Fatalf("panic not mapped to envelope: %s", rec.Body.String())
	}
}
