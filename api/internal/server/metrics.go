// Lightweight Prometheus text metrics for console-api (NFR-9 / M3).
package server

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type metrics struct {
	httpTotal   atomic.Uint64
	httpErrors  atomic.Uint64
	coreCalls   atomic.Uint64
	coreErrors  atomic.Uint64
	coreLatency atomic.Uint64 // cumulative microseconds
	started     time.Time
}

func newMetrics() *metrics {
	return &metrics{started: time.Now()}
}

func (m *metrics) IncHTTP(status int) {
	m.httpTotal.Add(1)
	if status >= 500 {
		m.httpErrors.Add(1)
	}
}

func (m *metrics) ObserveCore(err error, d time.Duration) {
	m.coreCalls.Add(1)
	m.coreLatency.Add(uint64(d.Microseconds()))
	if err != nil {
		m.coreErrors.Add(1)
	}
}

func (a *App) handleMetrics(w http.ResponseWriter, r *http.Request) {
	m := a.metrics
	if m == nil {
		w.WriteHeader(http.StatusOK)
		return
	}
	calls := m.coreCalls.Load()
	var avg float64
	if calls > 0 {
		avg = float64(m.coreLatency.Load()) / float64(calls) / 1000.0 // ms
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = fmt.Fprintf(w, `# HELP gvos_console_http_requests_total Total HTTP requests handled by console-api.
# TYPE gvos_console_http_requests_total counter
gvos_console_http_requests_total %d
# HELP gvos_console_http_errors_total HTTP 5xx responses.
# TYPE gvos_console_http_errors_total counter
gvos_console_http_errors_total %d
# HELP gvos_console_core_calls_total Outbound calls to gvos-core.
# TYPE gvos_console_core_calls_total counter
gvos_console_core_calls_total %d
# HELP gvos_console_core_errors_total Failed outbound core calls.
# TYPE gvos_console_core_errors_total counter
gvos_console_core_errors_total %d
# HELP gvos_console_core_latency_avg_ms Average core round-trip latency in milliseconds.
# TYPE gvos_console_core_latency_avg_ms gauge
gvos_console_core_latency_avg_ms %.3f
# HELP gvos_console_uptime_seconds Process uptime.
# TYPE gvos_console_uptime_seconds gauge
gvos_console_uptime_seconds %.0f
`,
		m.httpTotal.Load(), m.httpErrors.Load(),
		calls, m.coreErrors.Load(), avg,
		time.Since(m.started).Seconds(),
	)
}
