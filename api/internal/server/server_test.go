// Process-level smoke test: real router + middleware chain + auth +
// RBAC + dashboard proxy + audit query, with a fake store and a mock
// core. This is the FR-PLAT-002/003/004/005 + FR-DASH-001 acceptance
// path that CI can run without Postgres.
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/auth"
	"github.com/gvos-io/gvos-console/api/internal/bff/coreclient"
	"github.com/gvos-io/gvos-console/api/internal/conf"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

// fakeStore implements store.Store with just enough behavior.
type fakeStore struct {
	users         map[string]*store.User
	audits        []*store.AuditLog
	idems         []*store.IdemRecord // audit-only idempotency records
	approvals     []*store.Approval
	pingErr       error
	updateUserErr error // forces UpdateUser to fail (typed-error tests)
	staleFailed   int   // FailStaleRunningTasks invocations
}

func (f *fakeStore) UserByUsername(_ context.Context, username string) (*store.User, error) {
	if u, ok := f.users[username]; ok {
		return u, nil
	}
	return nil, store.ErrNotFound
}

func (f *fakeStore) UserByID(_ context.Context, id string) (*store.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, store.ErrNotFound
}

func (f *fakeStore) TouchLogin(context.Context, string) error { return nil }
func (f *fakeStore) InsertAudit(_ context.Context, a *store.AuditLog) error {
	f.audits = append(f.audits, a)
	return nil
}
func (f *fakeStore) ListAudits(_ context.Context, actor, action, _ string, limit int) (*store.AuditPage, error) {
	if limit <= 0 {
		limit = 50
	}
	page := &store.AuditPage{Items: []store.AuditLog{}}
	for i := len(f.audits) - 1; i >= 0 && len(page.Items) < limit; i-- {
		a := f.audits[i]
		if action != "" && a.Action != action {
			continue
		}
		if actor != "" && a.ActorUserID != actor {
			continue
		}
		page.Items = append(page.Items, *a)
	}
	return page, nil
}
func (f *fakeStore) PutIdem(_ context.Context, rec *store.IdemRecord) error {
	// Mirror the real store's first-write-wins (unique constraint).
	for _, old := range f.idems {
		if old.UserID == rec.UserID && old.IdemKey == rec.IdemKey && old.Route == rec.Route {
			return nil
		}
	}
	f.idems = append(f.idems, rec)
	return nil
}
func (f *fakeStore) Ping(context.Context) error { return f.pingErr }
func (f *fakeStore) Close()                     {}

// User-management surface (FR-SYS-002) — unused by these tests.
func (f *fakeStore) ListUsers(context.Context) ([]map[string]any, error) {
	return []map[string]any{}, nil
}
func (f *fakeStore) CreateUser(context.Context, *store.User) error { return nil }
func (f *fakeStore) UpdateUser(_ context.Context, id string, displayName, status *string, roles []string, tenantID *string) error {
	if f.updateUserErr != nil {
		return f.updateUserErr
	}
	for _, u := range f.users {
		if u.ID == id {
			if displayName != nil {
				u.DisplayName = *displayName
			}
			if status != nil {
				u.Status = *status
			}
			if roles != nil {
				u.Roles = roles
			}
			if tenantID != nil {
				u.TenantID = *tenantID
			}
			return nil
		}
	}
	return store.ErrNotFound
}
func (f *fakeStore) SetPassword(context.Context, string, string) error { return nil }
func (f *fakeStore) ListRoles(context.Context) ([]map[string]any, error) {
	return []map[string]any{}, nil
}

// Task surface (FR-TASK-*).
func (f *fakeStore) CreateTask(context.Context, *store.Task) error      { return nil }
func (f *fakeStore) ClaimNextTask(context.Context) (*store.Task, error) { return nil, nil }
func (f *fakeStore) TaskRunning(context.Context, string) error          { return nil }
func (f *fakeStore) TaskProgress(context.Context, string, int) error    { return nil }
func (f *fakeStore) TaskSucceeded(context.Context, string) error        { return nil }
func (f *fakeStore) TaskFailed(context.Context, string, string) error   { return nil }
func (f *fakeStore) TaskResult(context.Context, string, string) error   { return nil }
func (f *fakeStore) ListTasks(context.Context, string) ([]store.Task, error) {
	return []store.Task{}, nil
}
func (f *fakeStore) TaskByID(context.Context, string) (*store.Task, error) {
	return nil, store.ErrNotFound
}

// Alerts (FR-RT-002) — minimal for these tests.
func (f *fakeStore) UpsertAlert(context.Context, *store.Alert) error { return nil }
func (f *fakeStore) ListAlerts(context.Context, string, string, int) ([]store.Alert, error) {
	return []store.Alert{}, nil
}

func (f *fakeStore) CreateApproval(_ context.Context, a *store.Approval) error {
	if a.Status == "" {
		a.Status = "pending"
	}
	f.approvals = append(f.approvals, a)
	return nil
}
func (f *fakeStore) ListApprovals(_ context.Context, status string, limit int) ([]store.Approval, error) {
	out := []store.Approval{}
	for _, a := range f.approvals {
		if status == "" || a.Status == status {
			out = append(out, *a)
		}
	}
	return out, nil
}
func (f *fakeStore) GetApproval(_ context.Context, id string) (*store.Approval, error) {
	for _, a := range f.approvals {
		if a.ID == id {
			return a, nil
		}
	}
	return nil, store.ErrNotFound
}
func (f *fakeStore) DecideApproval(_ context.Context, id, status, decidedBy, note string) error {
	for _, a := range f.approvals {
		if a.ID == id {
			a.Status = status
			a.DecidedBy = decidedBy
			if note != "" {
				a.Note = note
			}
			return nil
		}
	}
	return store.ErrNotFound
}
func (f *fakeStore) AddAccountNote(context.Context, *store.AccountNote) error { return nil }
func (f *fakeStore) ListAccountNotes(context.Context, string, int) ([]store.AccountNote, error) {
	return nil, nil
}
func (f *fakeStore) CreateTicket(context.Context, *store.Ticket) error { return nil }
func (f *fakeStore) GetTicket(context.Context, string) (*store.Ticket, error) {
	return nil, store.ErrNotFound
}
func (f *fakeStore) ListTickets(context.Context, string, string, int) ([]store.Ticket, error) {
	return nil, nil
}
func (f *fakeStore) UpdateTicketStatus(context.Context, string, string) error { return nil }

// Housekeeping + status probe.
func (f *fakeStore) DeleteExpiredIdem(context.Context) (int64, error) { return 0, nil }
func (f *fakeStore) DeleteStaleTasks(context.Context, time.Duration) (int64, error) {
	return 0, nil
}
func (f *fakeStore) FailStaleRunningTasks(context.Context, time.Duration) (int64, error) {
	f.staleFailed++
	return 0, nil
}
func (f *fakeStore) UserStatus(ctx context.Context, id string) (string, error) {
	if u, ok := f.users["admin"]; ok && u.ID == id {
		return u.Status, nil
	}
	if u, ok := f.users["finance"]; ok && u.ID == id {
		return u.Status, nil
	}
	return "", store.ErrNotFound
}

func newTestApp(t *testing.T, coreSrv *httptest.Server) (*App, *fakeStore) {
	t.Helper()
	hash, err := auth.HashPassword("admin-pass-123")
	if err != nil {
		t.Fatal(err)
	}
	fs := &fakeStore{users: map[string]*store.User{
		"admin": {ID: "u-admin", Username: "admin", PasswordHash: hash, Status: "active",
			Roles: []string{"super_admin"}, Perms: []string{"*"}},
		"finance": {ID: "u-fin", Username: "finance", PasswordHash: hash, Status: "active",
			Roles: []string{"finance"}, Perms: []string{"ops.dashboard.read", "ops.accounts.topup"}},
	}}
	cfg := &conf.Config{
		HTTPAddr: ":0", DBDSN: "fake", JWTSecret: "0123456789abcdef0123456789abcdef",
		CoreBaseURL: coreSrv.URL, CoreAPIKey: "gvos_test", CoreTimeout: 5 * time.Second,
		StatsCacheTTL: 10 * time.Second,
	}
	app := &App{
		cfg: cfg, st: fs, tokens: auth.NewManager(cfg.JWTSecret),
		core:     coreclient.New(cfg.CoreBaseURL, cfg.CoreAPIKey, cfg.CoreTimeout),
		audit:    audit.New(fs),
		sessions: newSessionGate(""),
		metrics:  newMetrics(),
	}
	app.statsCacheInit()
	app.hub = newHub() // realtime needs the hub; no NATS in tests
	return app, fs
}

func postJSON(h http.Handler, path, bearer, body string) *httptest.ResponseRecorder {
	var rdr *bytes.Reader
	if body != "" {
		rdr = bytes.NewReader([]byte(body))
	} else {
		rdr = bytes.NewReader(nil)
	}
	req := httptest.NewRequest("POST", path, rdr)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func get(h http.Handler, path, bearer string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func loginToken(t *testing.T, h http.Handler, user, pass string) string {
	t.Helper()
	rec := postJSON(h, "/api/v1/auth/login", "", `{"username":"`+user+`","password":"`+pass+`"}`)
	if rec.Code != 200 {
		t.Fatalf("login %s failed: %d %s", user, rec.Code, rec.Body.String())
	}
	var resp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp.AccessToken
}

func TestLoginFlowAndAudit(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mock core /healthz + /v1/stats.
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"live_calls":3,"cdrs":120,"uptime_s":600,"mode":"memory","nats":"jetstream"}`))
	}))
	defer core.Close()

	app, fs := newTestApp(t, core)
	h := app.Routes()

	// Wrong password → 401 + auth.login_failed audit.
	rec := postJSON(h, "/api/v1/auth/login", "", `{"username":"admin","password":"wrong"}`)
	if rec.Code != 401 {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	found := false
	for _, a := range fs.audits {
		if a.Action == "auth.login_failed" {
			found = true
		}
	}
	if !found {
		t.Fatal("login_failed not audited")
	}

	// Correct login → token + auth.login audit.
	tok := loginToken(t, h, "admin", "admin-pass-123")
	found = false
	for _, a := range fs.audits {
		if a.Action == "auth.login" && a.ActorUserID == "u-admin" {
			found = true
		}
	}
	if !found {
		t.Fatal("successful login not audited")
	}

	// Dashboard proxy (FR-DASH-001): core payload passes through.
	rec = get(h, "/api/v1/ops/dashboard/stats", tok)
	if rec.Code != 200 {
		t.Fatalf("dashboard failed: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"live_calls":3`) {
		t.Fatalf("stats not passed through: %s", rec.Body.String())
	}

	// Me (FR-PLAT-003).
	rec = get(h, "/api/v1/auth/me", tok)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"username":"admin"`) {
		t.Fatalf("me failed: %d %s", rec.Code, rec.Body.String())
	}

	// Audit query (FR-PLAT-005) with wildcard super_admin.
	rec = get(h, "/api/v1/audit", tok)
	if rec.Code != 200 {
		t.Fatalf("audit query failed: %d %s", rec.Code, rec.Body.String())
	}

	// RBAC (FR-PLAT-004): finance lacks ops.audit.read → 403.
	finTok := loginToken(t, h, "finance", "admin-pass-123")
	rec = get(h, "/api/v1/audit", finTok)
	if rec.Code != 403 {
		t.Fatalf("finance should not read audit, got %d", rec.Code)
	}
	// finance CAN read dashboard.
	rec = get(h, "/api/v1/ops/dashboard/stats", finTok)
	if rec.Code != 200 {
		t.Fatalf("finance dashboard denied: %d", rec.Code)
	}

	// No token → 401.
	rec = get(h, "/api/v1/ops/dashboard/stats", "")
	if rec.Code != 401 {
		t.Fatalf("no-token request should 401, got %d", rec.Code)
	}
}

func TestDashboardCoreDown(t *testing.T) {
	// Dead core: connection refused.
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	dead.Close()

	app, _ := newTestApp(t, dead)
	h := app.Routes()
	tok := loginToken(t, h, "admin", "admin-pass-123")

	rec := get(h, "/api/v1/ops/dashboard/stats", tok)
	if rec.Code != 503 {
		t.Fatalf("core down should be 503, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "CORE_UNAVAILABLE") {
		t.Fatalf("error envelope missing: %s", rec.Body.String())
	}
}

func TestHealthAndReady(t *testing.T) {
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer core.Close()

	app, _ := newTestApp(t, core)
	h := app.Routes()

	if rec := get(h, "/healthz", ""); rec.Code != 200 {
		t.Fatalf("healthz: %d", rec.Code)
	}
	if rec := get(h, "/readyz", ""); rec.Code != 200 {
		t.Fatalf("readyz: %d %s", rec.Code, rec.Body.String())
	}
}
