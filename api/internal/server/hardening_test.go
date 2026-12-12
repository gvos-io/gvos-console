// Session/auth hardening regressions.
//
// The original defects (all reproduced before the fix):
//   - Refresh minted new tokens from the CACHED refresh record: a
//     disabled operator kept renewing for the token's whole 7-day
//     life, and role/permission changes never took effect;
//   - disabling a user or resetting their password revoked nothing:
//     access tokens live 8h, so a "disabled" account stayed fully
//     operational;
//   - clientIP believed the leftmost X-Forwarded-For entry: rotating
//     the header gave every login attempt a fresh lockout bucket, an
//     unlimited password-guess rate;
//   - the memory session gate's maps only ever grew (login buckets
//     below the lock threshold, refresh records nobody consumed).
package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gvos-io/gvos-console/api/internal/store"
)

func newCore200() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"live_calls":0,"cdrs":0,"uptime_s":1,"mode":"memory","nats":"off"}`))
	}))
}

// loginFull logs in and returns the access + refresh token.
func loginFull(t *testing.T, h http.Handler, user, pass string) (string, string) {
	t.Helper()
	rec := postJSON(h, "/api/v1/auth/login", "", `{"username":"`+user+`","password":"`+pass+`"}`)
	if rec.Code != 200 {
		t.Fatalf("login %s = %d %s", user, rec.Code, rec.Body.String())
	}
	var resp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp.AccessToken, resp.RefreshToken
}

func putJSON(h http.Handler, path, bearer, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("PUT", path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestDisableKillsAccessAndRefreshTokens(t *testing.T) {
	core := newCore200()
	defer core.Close()
	app, _ := newTestApp(t, core)
	h := app.Routes()

	finAccess, finRefresh := loginFull(t, h, "finance", "admin-pass-123")
	adminTok, _ := loginFull(t, h, "admin", "admin-pass-123")

	// Sanity: the finance session works before the disable.
	if rec := get(h, "/api/v1/ops/dashboard/stats", finAccess); rec.Code != 200 {
		t.Fatalf("pre-disable dashboard = %d %s", rec.Code, rec.Body.String())
	}

	if rec := putJSON(h, "/api/v1/users/u-fin", adminTok, `{"status":"disabled"}`); rec.Code != 200 {
		t.Fatalf("disable = %d %s", rec.Code, rec.Body.String())
	}

	// The 8h access token must die with the disable, not at expiry.
	if rec := get(h, "/api/v1/ops/dashboard/stats", finAccess); rec.Code != 401 {
		t.Errorf("disabled user's access token still works: %d", rec.Code)
	}
	// The refresh token must not mint a new session either.
	if rec := postJSON(h, "/api/v1/auth/refresh", "", `{"refresh_token":"`+finRefresh+`"}`); rec.Code != 401 {
		t.Errorf("refresh after disable = %d, want 401", rec.Code)
	}
	// The admin's own session is untouched.
	if rec := get(h, "/api/v1/ops/dashboard/stats", adminTok); rec.Code != 200 {
		t.Errorf("admin session collateral damage: %d", rec.Code)
	}
}

func TestResetPasswordRevokesSessions(t *testing.T) {
	core := newCore200()
	defer core.Close()
	app, _ := newTestApp(t, core)
	h := app.Routes()

	finAccess, finRefresh := loginFull(t, h, "finance", "admin-pass-123")
	adminTok, _ := loginFull(t, h, "admin", "admin-pass-123")

	rec := postJSON(h, "/api/v1/users/u-fin/reset-password", adminTok, "")
	if rec.Code != 200 {
		t.Fatalf("reset-password = %d %s", rec.Code, rec.Body.String())
	}
	// A reset is a forced logout: the old credentials may be the
	// compromised thing.
	if rec := get(h, "/api/v1/ops/dashboard/stats", finAccess); rec.Code != 401 {
		t.Errorf("access token survived a password reset: %d", rec.Code)
	}
	if rec := postJSON(h, "/api/v1/auth/refresh", "", `{"refresh_token":"`+finRefresh+`"}`); rec.Code != 401 {
		t.Errorf("refresh token survived a password reset: %d", rec.Code)
	}
}

func TestRefreshRejectedForDisabledUser(t *testing.T) {
	core := newCore200()
	defer core.Close()
	app, fs := newTestApp(t, core)
	h := app.Routes()

	_, finRefresh := loginFull(t, h, "finance", "admin-pass-123")
	// Disable behind the gate's back (direct store mutation): even
	// without the revocation call, the refresh itself must re-validate.
	fs.users["finance"].Status = "disabled"

	if rec := postJSON(h, "/api/v1/auth/refresh", "", `{"refresh_token":"`+finRefresh+`"}`); rec.Code != 401 {
		t.Fatalf("refresh for a disabled user = %d, want 401", rec.Code)
	}
}

func TestRefreshPicksUpFreshRolesPerms(t *testing.T) {
	core := newCore200()
	defer core.Close()
	app, fs := newTestApp(t, core)
	h := app.Routes()

	_, finRefresh := loginFull(t, h, "finance", "admin-pass-123")
	// finance lacks ops.audit.read at login time.
	// An admin grants it while the session lives.
	fs.users["finance"].Perms = append(fs.users["finance"].Perms, "ops.audit.read")

	rec := postJSON(h, "/api/v1/auth/refresh", "", `{"refresh_token":"`+finRefresh+`"}`)
	if rec.Code != 200 {
		t.Fatalf("refresh = %d %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	// The NEW access token must carry the new permission — the cached
	// record used to freeze roles/perms for the refresh token's life.
	if rec := get(h, "/api/v1/audit", resp.AccessToken); rec.Code != 200 {
		t.Errorf("refreshed token perms = %d, want 200 (stale cached roles)", rec.Code)
	}
}

func TestLoginLockoutIgnoresSpoofedXFF(t *testing.T) {
	core := newCore200()
	defer core.Close()
	app, _ := newTestApp(t, core) // no trusted proxies configured
	h := app.Routes()

	tryLogin := func(xff string) int {
		req := httptest.NewRequest("POST", "/api/v1/auth/login",
			strings.NewReader(`{"username":"admin","password":"wrong"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", xff)
		req.RemoteAddr = "203.0.113.9:4444"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	for i := 0; i < loginFailLimit; i++ {
		if code := tryLogin(fmt.Sprintf("10.0.0.%d", i)); code == http.StatusTooManyRequests {
			t.Fatalf("locked too early at attempt %d", i+1)
		}
	}
	// Every attempt wore a different spoofed XFF; the real peer never
	// changed, so the bucket must have filled.
	if code := tryLogin("10.0.0.99"); code != http.StatusTooManyRequests {
		t.Fatalf("rotating X-Forwarded-For bypassed the lockout: %d", code)
	}
}

func TestTrustedProxyXFFHonored(t *testing.T) {
	core := newCore200()
	defer core.Close()
	app, _ := newTestApp(t, core)
	app.trustedProxies = parseTrustedProxies([]string{"198.51.100.7"})
	h := app.Routes()

	tryLogin := func(xff string) int {
		req := httptest.NewRequest("POST", "/api/v1/auth/login",
			strings.NewReader(`{"username":"admin","password":"wrong"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", xff)
		req.RemoteAddr = "198.51.100.7:5555" // the trusted proxy itself
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	for i := 0; i < loginFailLimit; i++ {
		tryLogin("192.0.2.50")
	}
	if code := tryLogin("192.0.2.50"); code != http.StatusTooManyRequests {
		t.Fatalf("client behind the trusted proxy was not locked: %d", code)
	}
	// A DIFFERENT real client behind the same proxy keeps its own bucket.
	if code := tryLogin("192.0.2.51"); code == http.StatusTooManyRequests {
		t.Fatal("lockout bled across proxy clients")
	}
}

func TestParsePriceRejectsNonFiniteAndNegative(t *testing.T) {
	var out float64
	for _, bad := range []string{"NaN", "nan", "Inf", "+Inf", "-Inf", "infinity", "-1", "-0.5"} {
		if v, err := parsePrice(bad, &out); err == nil {
			t.Errorf("parsePrice(%q) = %v, want rejection", bad, v)
		}
	}
	for _, good := range []string{"0", "0.06", "12.3456"} {
		if _, err := parsePrice(good, &out); err != nil {
			t.Errorf("parsePrice(%q) rejected: %v", good, err)
		}
	}
}

func TestUserUpdateUnknownRoleIs400(t *testing.T) {
	core := newCore200()
	defer core.Close()
	app, fs := newTestApp(t, core)
	fs.updateUserErr = fmt.Errorf("%w %q", store.ErrUnknownRole, "nope")
	h := app.Routes()
	adminTok, _ := loginFull(t, h, "admin", "admin-pass-123")

	rec := putJSON(h, "/api/v1/users/u-fin", adminTok, `{"roles":["nope"]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown role = %d body=%s, want 400", rec.Code, rec.Body.String())
	}
}

func TestMemSessionGateSweepsExpired(t *testing.T) {
	g := newMemSessionGate()
	now := time.Now()
	g.mu.Lock()
	g.login["1.2.3.4|bob"] = &loginBucket{fails: 2, window: now.Add(-2 * loginFailWindow)}
	g.refresh["old"] = &refreshRec{UserID: "u", Expires: now.Add(-time.Hour).Unix()}
	g.userRevoked["u2"] = now.Add(-time.Minute)
	g.revoked["jti-old"] = now.Add(-time.Minute)
	g.lastSweep = now.Add(-2 * time.Minute) // let the amortized sweep run
	g.mu.Unlock()

	g.RecordFail("9.9.9.9", "carol") // triggers the sweep

	g.mu.Lock()
	_, loginLeft := g.login["1.2.3.4|bob"]
	_, refreshLeft := g.refresh["old"]
	_, userLeft := g.userRevoked["u2"]
	_, jtiLeft := g.revoked["jti-old"]
	_, carol := g.login["9.9.9.9|carol"]
	g.mu.Unlock()
	if loginLeft || refreshLeft || userLeft || jtiLeft {
		t.Errorf("sweep left dead entries: login=%v refresh=%v user=%v jti=%v",
			loginLeft, refreshLeft, userLeft, jtiLeft)
	}
	if !carol {
		t.Error("sweep dropped the live entry recorded by this very call")
	}
}

func TestRevokeUserRefreshDropsEveryToken(t *testing.T) {
	g := newMemSessionGate()
	t1 := g.IssueRefresh("u1", "a", "", nil, nil)
	t2 := g.IssueRefresh("u1", "a", "", nil, nil)
	other := g.IssueRefresh("u2", "b", "", nil, nil)
	g.RevokeUserRefresh("u1")
	if _, ok := g.ConsumeRefresh(t1); ok {
		t.Error("token 1 of the revoked user survived")
	}
	if _, ok := g.ConsumeRefresh(t2); ok {
		t.Error("token 2 of the revoked user survived")
	}
	if _, ok := g.ConsumeRefresh(other); !ok {
		t.Error("another user's token was revoked")
	}
}

func TestFailStaleRunningTasksAtBoot(t *testing.T) {
	core := newCore200()
	defer core.Close()
	app, fs := newTestApp(t, core)
	app.taskDir = t.TempDir()
	app.failStaleRunningTasks()
	if fs.staleFailed != 1 {
		t.Errorf("FailStaleRunningTasks called %d times at boot, want 1", fs.staleFailed)
	}
}
