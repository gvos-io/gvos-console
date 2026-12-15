// Package server assembles the console-api application: middleware,
// routes, and handler groups. Route table lives here so the RBAC
// declaration per endpoint stays in one reviewable place.
package server

import (
	"context"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/gvos-io/gvos-console/api/internal/audit"
	"github.com/gvos-io/gvos-console/api/internal/auth"
	"github.com/gvos-io/gvos-console/api/internal/bff/coreclient"
	"github.com/gvos-io/gvos-console/api/internal/conf"
	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/rbac"
	"github.com/gvos-io/gvos-console/api/internal/store"
)

type App struct {
	cfg      *conf.Config
	st       store.Store
	ddl      store.Pooler // DDL surface (migrations/bootstrap)
	tokens   *auth.Manager
	core     *coreclient.Client
	audit    *audit.Auditor
	cache    *statsCache
	taskDir  string
	hub      *hub
	natsConn *nats.Conn
	sessions SessionGate
	metrics  *metrics
	// trustedProxies are the reverse-proxy networks whose
	// X-Forwarded-For may be believed (see conf.TrustedProxies).
	trustedProxies []*net.IPNet
}

// parseTrustedProxies turns the configured IP/CIDR list into matchers.
// Bare IPs are widened to a single-host CIDR. Unparseable entries are
// logged and skipped (fail-safe: they simply are not trusted).
func parseTrustedProxies(list []string) []*net.IPNet {
	var out []*net.IPNet
	for _, raw := range list {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if !strings.Contains(s, "/") {
			if ip := net.ParseIP(s); ip != nil {
				bits := 32
				if ip.To4() == nil {
					bits = 128
				}
				s = ip.String() + "/" + strconv.Itoa(bits)
			}
		}
		_, n, err := net.ParseCIDR(s)
		if err != nil {
			log.Printf("CONSOLE_TRUSTED_PROXIES: skipping %q: %v", raw, err)
			continue
		}
		out = append(out, n)
	}
	return out
}

func New(cfg *conf.Config) (*App, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	st, err := store.Open(ctx, cfg.DBDSN)
	if err != nil {
		return nil, err
	}

	app := &App{
		cfg:      cfg,
		st:       st,
		ddl:      st.Pool(),
		tokens:   auth.NewManager(cfg.JWTSecret),
		core:     coreclient.New(cfg.CoreBaseURL, cfg.CoreAPIKey, cfg.CoreTimeout),
		audit:    audit.New(st),
		sessions: newSessionGate(cfg.RedisURL),
		metrics:  newMetrics(),

		trustedProxies: parseTrustedProxies(cfg.TrustedProxies),
	}
	app.core.SetObserver(func(err error, d time.Duration) {
		app.metrics.ObserveCore(err, d)
	})
	// Audit records must attribute the same client IP as the login
	// lockout buckets: hand the app-level trusted-proxy resolver to the
	// auditor (without it, audit falls back to the raw peer address and
	// silently disagrees behind a reverse proxy).
	app.audit.SetIPResolver(app.clientIP)

	if err := app.migrate(ctx); err != nil {
		st.Close()
		return nil, err
	}
	if err := app.bootstrapAdmin(ctx); err != nil {
		st.Close()
		return nil, err
	}
	app.statsCacheInit()
	app.StartTasks()
	app.startRealtime()
	return app, nil
}

func (a *App) Close() {
	if a.natsConn != nil {
		_ = a.natsConn.Drain()
	}
	if a.st != nil {
		a.st.Close()
	}
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()

	// Health (FR-PLAT-001): liveness without dependencies.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Readiness: PG must answer; core is reported but not fatal for
	// readiness (console degrades, it does not die with core).
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := a.st.Ping(r.Context()); err != nil {
			httpx.Error(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "console database unavailable")
			return
		}
		coreOK := a.core.Healthy(r.Context())
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"db":   "ok",
			"core": boolStr(coreOK),
		})
	})

	// Auth (FR-PLAT-003) + M3 refresh.
	mux.HandleFunc("POST /api/v1/auth/login", a.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", a.Refresh)
	mux.Handle("POST /api/v1/auth/logout", a.wrap(a.Logout, ""))
	mux.Handle("GET /api/v1/auth/me", a.wrap(a.Me, ""))

	// Prometheus metrics (unauthenticated counters; gate at ingress).
	mux.HandleFunc("GET /metrics", a.handleMetrics)

	// Ops plane (FR-PLAT-002 proxy + FR-DASH-001).
	mux.Handle("GET /api/v1/ops/dashboard/stats", a.wrap(a.DashboardStats, "ops.dashboard.read"))

	// Audit (FR-PLAT-005).
	mux.Handle("GET /api/v1/audit", a.wrap(a.AuditList, "ops.audit.read"))

	// ---- M1: ops business proxy -------------------------------------
	// Accounts (FR-ACCT-001/002/003).
	mux.Handle("GET /api/v1/ops/accounts", a.wrap(a.proxyGet, "ops.accounts.read"))
	mux.Handle("POST /api/v1/ops/accounts", a.moneyAs("account.create", "ops.accounts.write"))
	mux.Handle("POST /api/v1/ops/accounts/{id}/topup", a.wrap(a.TopUp, "ops.accounts.topup"))

	// Rates (FR-RATE-001/002).
	mux.Handle("GET /api/v1/ops/rates", a.wrap(a.proxyGet, "ops.rates.read"))
	mux.Handle("PUT /api/v1/ops/rates", a.writeAs("rate.upsert", "ops.rates.write"))

	// Packages (FR-PKG-001/002).
	mux.Handle("GET /api/v1/ops/packages", a.wrap(a.proxyGet, "ops.packages.read"))
	mux.Handle("PUT /api/v1/ops/packages", a.writeAs("package.put", "ops.packages.write"))
	mux.Handle("GET /api/v1/ops/packages/usage", a.wrap(a.proxyGet, "ops.packages.read"))

	// Gateways (FR-GW-001/002).
	mux.Handle("GET /api/v1/ops/gateways", a.wrap(a.proxyGet, "ops.gateways.read"))
	mux.Handle("PUT /api/v1/ops/gateways", a.writeAs("gateway.put", "ops.gateways.write"))
	mux.Handle("DELETE /api/v1/ops/gateways/{id}", a.writeAs("gateway.put", "ops.gateways.write"))

	// CDRs (FR-CDR-001; export is client-side P0).
	mux.Handle("GET /api/v1/ops/cdrs", a.wrap(a.proxyGet, "ops.cdr.read"))

	// Recording (FR-REC-001 global toggle, FR-REC-002 playback).
	mux.Handle("GET /api/v1/ops/recording", a.wrap(a.proxyGet, "ops.recording.read"))
	mux.Handle("POST /api/v1/ops/recording", a.writeAs("recording.toggle", "ops.recording.write"))
	mux.Handle("GET /api/v1/ops/recording/{call_id}/{track}", a.wrap(a.RecordingPlay, "ops.recording.read"))
	mux.Handle("GET /api/v1/ops/recording/{call_id}", a.wrap(a.RecordingList, "ops.recording.read"))

	// Risk rules (FR-RISK-001/002).
	mux.Handle("GET /api/v1/ops/risk-rules", a.wrap(a.proxyGet, "ops.risk.read"))
	mux.Handle("PUT /api/v1/ops/risk-rules", a.writeAs("risk.replace", "ops.risk.write"))

	// Blocklist (FR-BL-001).
	mux.Handle("GET /api/v1/ops/blocklist-entries", a.wrap(a.proxyGet, "ops.blocklist.read"))
	mux.Handle("POST /api/v1/ops/blocklist-entries", a.writeAs("blocklist.write", "ops.blocklist.write"))
	mux.Handle("DELETE /api/v1/ops/blocklist-entries/{id}", a.writeAs("blocklist.write", "ops.blocklist.write"))
	mux.Handle("GET /api/v1/ops/blocklist-sources", a.wrap(a.proxyGet, "ops.blocklist.read"))

	// IP allowlist (FR-IP-001).
	mux.Handle("GET /api/v1/ops/ipallow/rules", a.wrap(a.proxyGet, "ops.ipallow.read"))
	mux.Handle("POST /api/v1/ops/ipallow/rules", a.writeAs("ipallow.write", "ops.ipallow.write"))
	mux.Handle("DELETE /api/v1/ops/ipallow/rules/{id}", a.writeAs("ipallow.write", "ops.ipallow.write"))

	// Registrations (FR-REG-001, read-only).
	mux.Handle("GET /api/v1/ops/registrations", a.wrap(a.proxyGet, "ops.registrations.read"))

	// core API keys (FR-KEY-001).
	mux.Handle("GET /api/v1/ops/keys", a.wrap(a.proxyGet, "ops.system.read"))
	mux.Handle("POST /api/v1/ops/keys", a.writeAs("key.write", "ops.keys.write"))
	mux.Handle("DELETE /api/v1/ops/keys/{prefix}", a.writeAs("key.write", "ops.keys.write"))

	// Reports (FR-RPT-001).
	mux.Handle("GET /api/v1/ops/reports", a.wrap(a.proxyGet, "ops.reports.read"))
	mux.Handle("GET /api/v1/ops/reports/views", a.wrap(a.proxyGet, "ops.reports.read"))
	mux.Handle("POST /api/v1/ops/reports/rollup", a.writeAs("report.rollup", "ops.reports.write"))

	// Webhooks admin (FR-WH-001) + delivery log/replay.
	mux.Handle("GET /api/v1/ops/webhooks", a.wrap(a.proxyGet, "ops.webhooks.read"))
	mux.Handle("POST /api/v1/ops/webhooks", a.writeAs("webhook.create", "ops.webhooks.write"))
	mux.Handle("DELETE /api/v1/ops/webhooks/{id}", a.writeAs("webhook.delete", "ops.webhooks.write"))
	mux.Handle("GET /api/v1/ops/webhooks/{id}/deliveries", a.wrap(a.proxyGet, "ops.webhooks.read"))
	mux.Handle("POST /api/v1/ops/webhooks/deliveries/{id}/replay", a.writeAs("webhook.replay", "ops.webhooks.write"))

	// AXB (FR-AXB-001).
	mux.Handle("POST /api/v1/ops/axb/bindings", a.writeAs("axb.bind", "ops.axb.write"))
	mux.Handle("GET /api/v1/ops/axb/bindings", a.wrap(a.proxyGet, "ops.axb.read"))
	mux.Handle("DELETE /api/v1/ops/axb/bindings/{x}", a.writeAs("axb.unbind", "ops.axb.write"))
	mux.Handle("GET /api/v1/ops/axb/stats", a.wrap(a.proxyGet, "ops.axb.read"))

	// DID inbound registry (P2; core /v1/admin/dids).
	mux.Handle("GET /api/v1/ops/dids", a.wrap(a.proxyGet, "ops.dids.read"))
	mux.Handle("POST /api/v1/ops/dids", a.writeAs("did.upsert", "ops.dids.write"))
	mux.Handle("DELETE /api/v1/ops/dids/{number}", a.writeAs("did.delete", "ops.dids.write"))

	// Forced teardown (FR-TEAR-001): core HTTP if present, else NATS.
	mux.Handle("POST /api/v1/ops/calls/{call_id}/teardown", a.wrap(a.TeardownCall, "ops.teardown.write"))

	// Async tasks (FR-TASK-001/002).
	mux.Handle("POST /api/v1/tasks", a.wrap(a.TaskCreate, ""))
	mux.Handle("GET /api/v1/tasks", a.wrap(a.TaskList, ""))
	mux.Handle("GET /api/v1/tasks/{id}/download", a.wrap(a.TaskDownload, ""))
	mux.Handle("POST /api/v1/tasks/rate-import/preview", a.wrap(a.RateImportPreview, "ops.rates.write"))

	// Account detail aggregation (FR-ACCT-004).
	mux.Handle("GET /api/v1/ops/accounts/{id}/detail", a.wrap(a.AccountDetail, "ops.accounts.read"))

	// Realtime SSE stream (FR-RT-001) — GET, long-lived; RBAC applies
	// through the stream wrapper (query-token fallback is scoped to
	// this route ONLY — EventSource cannot set headers).
	mux.Handle("GET /api/v1/ops/realtime/stream", rbac.RequireStream(a.tokens, "ops.dashboard.read")(http.HandlerFunc(a.RealtimeStream)))

	// Alert center (FR-RT-002): token-gated ingest + ops list.
	mux.HandleFunc("POST /api/v1/alerts/ingest", a.AlertIngest)
	mux.Handle("GET /api/v1/alerts", a.wrap(a.AlertList, "ops.dashboard.read"))

	// ---- Tenant portal (FR-PORTAL-001/002) ---------------------------
	// Read plane: /v1/tenant/* mirror. RequirePortal enforces that the
	// caller IS a tenant user (ops users 403).
	mux.Handle("GET /api/v1/portal/me", a.portalWrap(a.portalGet))
	mux.Handle("GET /api/v1/portal/dashboard/stats", a.portalWrap(a.portalGet))
	mux.Handle("GET /api/v1/portal/accounts", a.portalWrap(a.portalGet))
	mux.Handle("GET /api/v1/portal/cdrs", a.portalWrap(a.portalGet))
	mux.Handle("GET /api/v1/portal/cdr-stream", a.portalStreamWrap(a.portalCDRStream))
	mux.Handle("GET /api/v1/portal/packages/usage", a.portalWrap(a.portalGet))
	// Webhook self-service (the only tenant writes).
	mux.Handle("GET /api/v1/portal/webhooks", a.portalWrap(a.portalGet))
	mux.Handle("POST /api/v1/portal/webhooks", a.portalWrap(a.portalWrite))
	mux.Handle("DELETE /api/v1/portal/webhooks/{id}", a.portalWrap(a.portalWrite))

	// ---- Console-domain system --------------------------------------
	// Users / roles (FR-SYS-002).
	mux.Handle("GET /api/v1/users", a.wrap(a.UserList, "ops.users.admin"))
	mux.Handle("POST /api/v1/users", a.wrap(a.UserCreate, "ops.users.admin"))
	mux.Handle("PUT /api/v1/users/{id}", a.wrap(a.UserUpdate, "ops.users.admin"))
	mux.Handle("POST /api/v1/users/{id}/reset-password", a.wrap(a.UserResetPassword, "ops.users.admin"))
	mux.Handle("GET /api/v1/roles", a.wrap(a.RoleList, "ops.users.admin"))

	// System info (FR-SYS-001).
	mux.Handle("GET /api/v1/system/info", a.wrap(a.SystemInfo, "ops.system.read"))

	// Approvals / CRM notes / tickets (console-domain extras).
	mux.Handle("GET /api/v1/ops/approvals", a.wrap(a.ApprovalList, "ops.accounts.topup"))
	mux.Handle("POST /api/v1/ops/approvals", a.wrap(a.ApprovalCreate, "ops.accounts.topup"))
	mux.Handle("POST /api/v1/ops/approvals/{id}/decide", a.wrap(a.ApprovalDecide, "ops.accounts.topup"))
	mux.Handle("GET /api/v1/ops/accounts/{id}/notes", a.wrap(a.AccountNoteList, "ops.accounts.read"))
	mux.Handle("POST /api/v1/ops/accounts/{id}/notes", a.wrap(a.AccountNoteCreate, "ops.accounts.write"))
	mux.Handle("GET /api/v1/ops/tickets", a.wrap(a.TicketList, "ops.accounts.read"))
	mux.Handle("POST /api/v1/ops/tickets", a.wrap(a.TicketCreate, "ops.accounts.write"))
	mux.Handle("PUT /api/v1/ops/tickets/{id}", a.wrap(a.TicketUpdate, "ops.accounts.write"))

	// Account CSV import preview (FR-TASK-002 complement).
	mux.Handle("POST /api/v1/tasks/account-import/preview", a.wrap(a.AccountImportPreview, "ops.accounts.write"))

	return a.chain(mux)
}

// wrap applies the auth+RBAC middleware (JWT-verified claims are
// injected before the handler runs; permission "" = authenticated only).
// Revoked JTIs (logout) and revoked USERS (admin disable, password
// reset — access tokens live 8h, the kill switch makes them die now)
// are rejected after verify.
func (a *App) wrap(h http.HandlerFunc, permission string) http.Handler {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claims := rbac.ClaimsFrom(r); claims != nil && a.sessions != nil &&
			(a.sessions.IsRevoked(claims.JTI) || a.sessions.IsUserRevoked(claims.Sub)) {
			httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "session revoked")
			return
		}
		h(w, r)
	})
	return rbac.Require(a.tokens, permission)(inner)
}

// writeAs wraps proxyWrite with its audit action code.
func (a *App) writeAs(action string, permission string) http.Handler {
	return a.wrap(func(w http.ResponseWriter, r *http.Request) {
		a.proxyWrite(w, r, action)
	}, permission)
}

// moneyAs wraps proxyMoney with its audit action code.
func (a *App) moneyAs(action string, permission string) http.Handler {
	return a.wrap(func(w http.ResponseWriter, r *http.Request) {
		a.proxyMoney(w, r, action)
	}, permission)
}

// portalWrap applies the tenant-plane guard (ops users rejected).
// Same revocation checks as wrap: a logout (JTI) or an admin disable
// /password reset (user kill switch) must stop portal sessions too —
// the stream variant already checked, the HTTP plane did not.
func (a *App) portalWrap(h http.HandlerFunc) http.Handler {
	return rbac.RequirePortal(a.tokens)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claims := rbac.ClaimsFrom(r); claims != nil && a.sessions != nil &&
			(a.sessions.IsRevoked(claims.JTI) || a.sessions.IsUserRevoked(claims.Sub)) {
			httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "session revoked")
			return
		}
		h(w, r)
	}))
}

// portalStreamWrap allows ?access_token= for browser WebSocket (no custom headers).
func (a *App) portalStreamWrap(h http.HandlerFunc) http.Handler {
	return rbac.RequirePortalToken(a.tokens, auth.BearerOrQuery)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claims := rbac.ClaimsFrom(r); claims != nil && a.sessions != nil &&
			(a.sessions.IsRevoked(claims.JTI) || a.sessions.IsUserRevoked(claims.Sub)) {
			httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "session revoked")
			return
		}
		h(w, r)
	}))
}

func (a *App) chain(mux *http.ServeMux) http.Handler {
	var h http.Handler = mux
	h = a.metricsMiddleware(h)
	h = httpx.RequestID(h)
	h = httpx.AccessLog(h)
	h = httpx.Recover(h)
	if len(a.cfg.CORSOrigins) > 0 {
		h = httpx.CORS(a.cfg.CORSOrigins)(h)
	}
	return h
}

func (a *App) metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" || strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			next.ServeHTTP(w, r)
			return
		}
		rw := &statusCapture{ResponseWriter: w, code: 200}
		next.ServeHTTP(rw, r)
		if a.metrics != nil {
			a.metrics.IncHTTP(rw.code)
		}
	})
}

type statusCapture struct {
	http.ResponseWriter
	code int
}

func (s *statusCapture) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusCapture) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func boolStr(b bool) string {
	if b {
		return "ok"
	}
	return "unreachable"
}
