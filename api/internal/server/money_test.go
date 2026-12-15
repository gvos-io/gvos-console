// Money-route idempotency semantics after the R2 downgrade: the
// console layer is AUDIT-ONLY — the client's Idempotency-Key is
// forwarded verbatim (core's withIdempotency is the dedup authority),
// retries are never replayed or 409'd by console, and a request
// without a client key passes through with no fabricated key and no
// audit row (the old BFF-generated per-request UUID deduped nothing).
package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type coreHit struct {
	method  string
	path    string
	idemKey string
	hasKey  bool
	body    string
}

// newRecordingCore captures every request core receives.
func newRecordingCore(t *testing.T, respBody string) (*httptest.Server, func() []coreHit) {
	t.Helper()
	var mu sync.Mutex
	var hits []coreHit
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf, _ := io.ReadAll(r.Body)
		_, hasKey := r.Header["Idempotency-Key"]
		mu.Lock()
		hits = append(hits, coreHit{
			method: r.Method, path: r.URL.Path,
			idemKey: r.Header.Get("Idempotency-Key"), hasKey: hasKey,
			body: string(buf),
		})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(respBody))
	}))
	return srv, func() []coreHit {
		mu.Lock()
		defer mu.Unlock()
		return append([]coreHit(nil), hits...)
	}
}

func postJSONKey(h http.Handler, path, bearer, body, idemKey string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if idemKey != "" {
		req.Header.Set("Idempotency-Key", idemKey)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// A retried keyed topup must reach core AGAIN (no console replay, no
// 409): core's withIdempotency owns the dedup decision. Console only
// leaves one audit record per key+route.
func TestProxyMoneyForwardsKeyAndAuditsOnly(t *testing.T) {
	coreSrv, hits := newRecordingCore(t, `{"ok":true,"balance":"10.0000"}`)
	defer coreSrv.Close()

	app, fs := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	const body = `{"delta":10,"reason":"r2"}`
	first := postJSONKey(h, "/api/v1/ops/accounts/acc-1/topup", tok, body, "key-abc")
	if first.Code != 200 {
		t.Fatalf("first topup = %d %s", first.Code, first.Body.String())
	}
	retry := postJSONKey(h, "/api/v1/ops/accounts/acc-1/topup", tok, body, "key-abc")
	if retry.Code != 200 {
		t.Fatalf("retry topup = %d %s", retry.Code, retry.Body.String())
	}
	if got := retry.Header().Get("X-Idempotent-Replay"); got != "" {
		t.Fatalf("console must not replay anymore, got X-Idempotent-Replay=%q", got)
	}

	got := hits()
	if len(got) != 2 {
		t.Fatalf("core saw %d requests, want 2 (console replay would show 1)", len(got))
	}
	for i, hit := range got {
		if hit.method != "POST" || hit.path != "/v1/admin/accounts/acc-1/topup" {
			t.Fatalf("hit %d = %s %s", i, hit.method, hit.path)
		}
		if !hit.hasKey || hit.idemKey != "key-abc" {
			t.Fatalf("hit %d: client key not forwarded verbatim: %q (present=%v)", i, hit.idemKey, hit.hasKey)
		}
	}

	if len(fs.idems) != 1 {
		t.Fatalf("audit records = %d, want 1 (first-wins per key+route)", len(fs.idems))
	}
	rec := fs.idems[0]
	if rec.IdemKey != "key-abc" || rec.Route != "POST /v1/admin/accounts/acc-1/topup" {
		t.Fatalf("audit record = %+v", rec)
	}
	if rec.ResponseStatus != 200 || !strings.Contains(string(rec.ResponseBody), "balance") {
		t.Fatalf("audit outcome summary missing: %+v", rec)
	}
	if rec.RequestHash == "" || rec.ExpiresAt.IsZero() {
		t.Fatalf("audit record incomplete: %+v", rec)
	}
}

// No client key → plain passthrough: core receives NO Idempotency-Key
// header (a fabricated per-request UUID would never match the
// browser's retry) and no audit row is written.
func TestProxyMoneyNoKeyIsPlainPassthrough(t *testing.T) {
	coreSrv, hits := newRecordingCore(t, `{"ok":true}`)
	defer coreSrv.Close()

	app, fs := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	rec := postJSONKey(h, "/api/v1/ops/accounts/acc-1/topup", tok, `{"delta":5}`, "")
	if rec.Code != 200 {
		t.Fatalf("topup = %d %s", rec.Code, rec.Body.String())
	}
	got := hits()
	if len(got) != 1 {
		t.Fatalf("core saw %d requests, want 1", len(got))
	}
	if got[0].hasKey {
		t.Fatalf("console fabricated an Idempotency-Key: %q", got[0].idemKey)
	}
	if len(fs.idems) != 0 {
		t.Fatalf("keyless request wrote %d audit rows, want 0", len(fs.idems))
	}
}

// The 128-char key bound (console_idempotency_keys.idem_key) survives
// the downgrade: an oversized key is a bad request, not a truncation.
func TestProxyMoneyRejectsOversizedKey(t *testing.T) {
	coreSrv, _ := newRecordingCore(t, `{"ok":true}`)
	defer coreSrv.Close()

	app, _ := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	rec := postJSONKey(h, "/api/v1/ops/accounts/acc-1/topup", tok,
		`{"delta":5}`, strings.Repeat("k", 129))
	if rec.Code != 400 {
		t.Fatalf("oversized key = %d, want 400", rec.Code)
	}
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &env) != nil || env.Error.Code != "BAD_REQUEST" {
		t.Fatalf("bad envelope: %s", rec.Body.String())
	}
}
