// Package conf loads the console environment (FR-PLAT-001, tech-design §7).
// All values come from env vars; no config files in the MVP.
package conf

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr          string
	DBDSN             string
	JWTSecret         string
	BootstrapPassword string
	CoreBaseURL       string
	CoreAPIKey        string
	CoreTimeout       time.Duration
	RedisURL          string // empty = disabled
	NATSURL           string // empty = SSE stats-snapshot degraded mode
	AlertSecret       string // empty = alert ingestion refused (fail-closed)
	CORSOrigins       []string
	LogLevel          string

	// OIDC/SSO (optional; discovery only until full exchange is wired).
	OIDCIssuer   string
	OIDCClientID string

	IdempotencyTTL time.Duration // default 24h
	StatsCacheTTL  time.Duration // default 10s

	// TrustedProxies are the reverse-proxy addresses (IP or CIDR) whose
	// X-Forwarded-For is believed for client-IP attribution (login
	// lockout). Empty = XFF is ignored entirely and the peer address is
	// the client — trusting an unconfigured proxy lets anyone rotate the
	// header and dodge the lockout (env CONSOLE_TRUSTED_PROXIES).
	TrustedProxies []string
}

func Load() (*Config, error) {
	cfg := &Config{
		HTTPAddr:          env("CONSOLE_HTTP_ADDR", ":8000"),
		DBDSN:             os.Getenv("CONSOLE_DB_DSN"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		BootstrapPassword: os.Getenv("CONSOLE_BOOTSTRAP_PASSWORD"),
		CoreBaseURL:       strings.TrimRight(os.Getenv("GVOS_CORE_BASE_URL"), "/"),
		CoreAPIKey:        os.Getenv("GVOS_CORE_API_KEY"),
		CoreTimeout:       10 * time.Second,
		RedisURL:          os.Getenv("REDIS_URL"),
		NATSURL:           os.Getenv("CONSOLE_NATS_URL"),
		AlertSecret:       os.Getenv("CONSOLE_ALERT_SECRET"),
		LogLevel:          env("LOG_LEVEL", "info"),
		OIDCIssuer:        os.Getenv("CONSOLE_OIDC_ISSUER"),
		OIDCClientID:      os.Getenv("CONSOLE_OIDC_CLIENT_ID"),
		IdempotencyTTL:    24 * time.Hour,
		StatsCacheTTL:     10 * time.Second,
	}
	if v := os.Getenv("GVOS_CORE_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("GVOS_CORE_TIMEOUT: %w", err)
		}
		cfg.CoreTimeout = d
	}
	if v := os.Getenv("CORS_ORIGINS"); v != "" {
		for _, o := range strings.Split(v, ",") {
			if o = strings.TrimSpace(o); o != "" {
				cfg.CORSOrigins = append(cfg.CORSOrigins, o)
			}
		}
	}
	if v := os.Getenv("CONSOLE_TRUSTED_PROXIES"); v != "" {
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(p); p != "" {
				cfg.TrustedProxies = append(cfg.TrustedProxies, p)
			}
		}
	}

	// Fail fast on the required set (AGENTS.md env table).
	switch {
	case cfg.DBDSN == "":
		return nil, errors.New("CONSOLE_DB_DSN is required")
	case len(cfg.JWTSecret) < 32:
		return nil, errors.New("JWT_SECRET must be at least 32 bytes")
	case cfg.CoreBaseURL == "":
		return nil, errors.New("GVOS_CORE_BASE_URL is required")
	case cfg.CoreAPIKey == "":
		return nil, errors.New("GVOS_CORE_API_KEY is required")
	}
	return cfg, nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
