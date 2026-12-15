// proxyWrite idempotency passthrough (R3): the generic ops write proxy
// forwards the client's Idempotency-Key verbatim so core endpoints
// wrapped in withIdempotency (packages, webhooks, keys, ...) keep their
// dedup through the console hop. Keyless requests must NOT gain a
// fabricated header, and the money-path 128-char bound applies here too.
package server

import (
	"encoding/json"
	"strings"
	"testing"
)

// A keyed generic write (POST /ops/webhooks → proxyWrite) must reach
// core with the client's Idempotency-Key verbatim.
func TestProxyWriteForwardsIdempotencyKey(t *testing.T) {
	coreSrv, hits := newRecordingCore(t, `{"id":"wh-1"}`)
	defer coreSrv.Close()

	app, _ := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	rec := postJSONKey(h, "/api/v1/ops/webhooks", tok,
		`{"url":"https://example.com/hook"}`, "key-write-1")
	if rec.Code != 200 {
		t.Fatalf("proxy write = %d %s", rec.Code, rec.Body.String())
	}

	got := hits()
	if len(got) != 1 {
		t.Fatalf("core saw %d requests, want 1", len(got))
	}
	if got[0].method != "POST" || got[0].path != "/v1/admin/webhooks" {
		t.Fatalf("core hit = %s %s", got[0].method, got[0].path)
	}
	if !got[0].hasKey || got[0].idemKey != "key-write-1" {
		t.Fatalf("client key not forwarded verbatim: %q (present=%v)", got[0].idemKey, got[0].hasKey)
	}
}

// No client key → plain passthrough: core receives NO Idempotency-Key
// header (same rule as the money path — a fabricated key would never
// match the browser's retry).
func TestProxyWriteNoKeyIsPlainPassthrough(t *testing.T) {
	coreSrv, hits := newRecordingCore(t, `{"id":"wh-1"}`)
	defer coreSrv.Close()

	app, _ := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	rec := postJSONKey(h, "/api/v1/ops/webhooks", tok,
		`{"url":"https://example.com/hook"}`, "")
	if rec.Code != 200 {
		t.Fatalf("proxy write = %d %s", rec.Code, rec.Body.String())
	}
	got := hits()
	if len(got) != 1 {
		t.Fatalf("core saw %d requests, want 1", len(got))
	}
	if got[0].hasKey {
		t.Fatalf("console fabricated an Idempotency-Key: %q", got[0].idemKey)
	}
}

// The 128-char bound mirrors proxyMoney: an oversized key is a 400
// rejected at the console edge — core is never called.
func TestProxyWriteRejectsOversizedKey(t *testing.T) {
	coreSrv, hits := newRecordingCore(t, `{"id":"wh-1"}`)
	defer coreSrv.Close()

	app, _ := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	rec := postJSONKey(h, "/api/v1/ops/webhooks", tok,
		`{"url":"https://example.com/hook"}`, strings.Repeat("k", 129))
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
	if got := hits(); len(got) != 0 {
		t.Fatalf("oversized key still reached core (%d hits)", len(got))
	}
}

// The read path stays key-free by construction; guard against a future
// refactor sneaking the header onto GET proxies.
func TestProxyGetDoesNotForwardIdempotencyKey(t *testing.T) {
	coreSrv, hits := newRecordingCore(t, `{"items":[]}`)
	defer coreSrv.Close()

	app, _ := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	rec := get(h, "/api/v1/ops/webhooks", tok)
	if rec.Code != 200 {
		t.Fatalf("proxy get = %d %s", rec.Code, rec.Body.String())
	}
	got := hits()
	if len(got) != 1 {
		t.Fatalf("core saw %d requests, want 1", len(got))
	}
	if got[0].hasKey {
		t.Fatalf("GET proxy forwarded an Idempotency-Key: %q", got[0].idemKey)
	}
}
