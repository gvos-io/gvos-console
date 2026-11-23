// In-process stats cache (FR-DASH-001; Redis-free MVP path from
// data-model §5.4 — TTL 10s, refresh bypass per §5.3).
package server

import (
	"net/http"
	"sync"
	"time"
)

type statsCache struct {
	mu        sync.Mutex
	body      []byte
	expiresAt time.Time
	ttl       time.Duration
}

func (a *App) statsCacheInit() {
	a.cache = &statsCache{ttl: a.cfg.StatsCacheTTL}
}

// serveStatsCache writes the cached body when fresh. Returns false
// when the caller must hit core (no entry, expired, or bypass).
func (a *App) serveStatsCache(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("Cache-Control") == "no-cache" {
		return false
	}
	a.cache.mu.Lock()
	defer a.cache.mu.Unlock()
	if len(a.cache.body) > 0 && time.Now().Before(a.cache.expiresAt) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-Cache", "hit")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(a.cache.body)
		return true
	}
	return false
}

// storeStatsCache replaces the cached snapshot.
func (a *App) storeStatsCache(body []byte) {
	a.cache.mu.Lock()
	defer a.cache.mu.Unlock()
	a.cache.body = body
	a.cache.expiresAt = time.Now().Add(a.cache.ttl)
}
