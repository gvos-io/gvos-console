// Approval money precision (R2): the delta travels create → jsonb
// payload → decide → core topup as the client's raw JSON literal
// (json.RawMessage), never through float64. A 4-decimal amount must
// arrive at core byte-identical, and so must a value beyond float64's
// 2^53 exact-integer horizon (the old unmarshal→marshal round trip
// silently rewrote both).
package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestApprovalDeltaRoundTripKeepsExactLiteral(t *testing.T) {
	cases := []struct {
		name    string
		delta   string // exact JSON literal as the client sends it
		payload string // expected literal inside the stored payload
	}{
		{"four decimals", `1234.5678`, `"delta":1234.5678`},
		{"tiny four decimals", `0.0001`, `"delta":0.0001`},
		{"beyond 2^53", `9007199254740993`, `"delta":9007199254740993`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var topupBodies []string
			coreSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, "/topup") {
					b, _ := io.ReadAll(r.Body)
					mu.Lock()
					topupBodies = append(topupBodies, string(b))
					mu.Unlock()
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"ok":true}`))
			}))
			defer coreSrv.Close()

			app, fs := newTestApp(t, coreSrv)
			h := app.Routes()
			tok := loginToken(t, h, "admin", "admin-pass-123")

			// Create the approval with the literal in the request body.
			rec := postJSON(h, "/api/v1/ops/approvals", tok,
				`{"kind":"topup","account_id":"acc-9","delta":`+tc.delta+`,"reason":"precision"}`)
			if rec.Code != 201 {
				t.Fatalf("create = %d %s", rec.Code, rec.Body.String())
			}
			var created struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil || created.ID == "" {
				t.Fatalf("no id in %s", rec.Body.String())
			}

			// The stored payload keeps the literal (no float round trip).
			row, err := fs.GetApproval(context.Background(), created.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(row.Payload), tc.payload) {
				t.Fatalf("stored payload = %s, want it to contain %s", row.Payload, tc.payload)
			}

			// Decide → core receives the same literal verbatim.
			rec = postJSON(h, "/api/v1/ops/approvals/"+created.ID+"/decide", tok,
				`{"decision":"approved"}`)
			if rec.Code != 200 {
				t.Fatalf("decide = %d %s", rec.Code, rec.Body.String())
			}
			mu.Lock()
			defer mu.Unlock()
			if len(topupBodies) != 1 {
				t.Fatalf("core saw %d topup calls, want 1", len(topupBodies))
			}
			if !strings.Contains(topupBodies[0], tc.payload) {
				t.Fatalf("core body = %s, want it to contain %s", topupBodies[0], tc.payload)
			}
			if !strings.Contains(topupBodies[0], `"reason":"precision"`) {
				t.Fatalf("reason lost: %s", topupBodies[0])
			}
		})
	}
}

// Validation semantics survive the RawMessage switch: a missing,
// non-numeric or zero delta is still a 400.
func TestApprovalCreateStillRejectsBadDelta(t *testing.T) {
	coreSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer coreSrv.Close()

	app, _ := newTestApp(t, coreSrv)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	for _, body := range []string{
		`{"kind":"topup","account_id":"acc-9"}`,
		`{"kind":"topup","account_id":"acc-9","delta":0}`,
		`{"kind":"topup","account_id":"acc-9","delta":"12.5"}`,
		`{"kind":"topup","account_id":"acc-9","delta":null}`,
	} {
		if rec := postJSON(h, "/api/v1/ops/approvals", tok, body); rec.Code != 400 {
			t.Fatalf("body %s = %d %s, want 400", body, rec.Code, rec.Body.String())
		}
	}
}
