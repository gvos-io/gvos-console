// Package coreclient: the single typed HTTP client to gvos-core
// (FR-PLAT-002). Authorization header is attached server-side only;
// the key never crosses into responses or logs (beyond its prefix).
package coreclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
)

type Client struct {
	baseURL  string
	apiKey   string
	http     *http.Client
	version  string
	observe  func(err error, d time.Duration) // optional metrics hook
}

// SetObserver attaches a latency/error callback (console /metrics).
func (c *Client) SetObserver(fn func(err error, d time.Duration)) {
	c.observe = fn
}

func New(baseURL, apiKey string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		http:    &http.Client{Timeout: timeout},
		version: "dev",
	}
}

// CoreError carries a decoded core error envelope so handlers can
// pass the code through instead of string-matching.
type CoreError struct {
	Status  int
	Code    string
	Message string
}

func (e *CoreError) Error() string {
	return fmt.Sprintf("core %d %s: %s", e.Status, e.Code, e.Message)
}

// Response is a generic core response: status + raw body. Money and
// billing semantics stay opaque (BFF must not re-interpret them).
type Response struct {
	Status int
	Body   []byte
}

// Do issues a request against core. method/path are core-plane paths
// (e.g. GET /v1/stats); body may be nil. requestID propagates
// X-Request-Id; idemKey, when non-empty, sets Idempotency-Key on
// money routes (FR-ACCT-003). actAsTenant, when non-empty, sets the
// X-GVOS-Tenant header: core's admin key then acts FOR that tenant on
// the tenant plane (portal requests carry the console user's tenant,
// not the key's — previously every portal user saw whatever tenant the
// single configured key happened to be bound to).
func (c *Client) Do(ctx context.Context, method, path string, body []byte, requestID, idemKey, actAsTenant string) (*Response, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, rdr)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", "gvos-console-api/"+c.version)
	if requestID != "" {
		req.Header.Set("X-Request-Id", requestID)
	}
	if idemKey != "" {
		req.Header.Set("Idempotency-Key", idemKey)
	}
	if actAsTenant != "" {
		req.Header.Set("X-GVOS-Tenant", actAsTenant)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	// Optional W3C trace context (OTel-compatible) when inbound.
	if tp := httpx.TraceParentFrom(ctx); tp != "" {
		req.Header.Set("traceparent", tp)
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		if c.observe != nil {
			c.observe(err, time.Since(start))
		}
		return nil, err // transport failure → CORE_UNAVAILABLE at the handler
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		if c.observe != nil {
			c.observe(err, time.Since(start))
		}
		return nil, err
	}

	// Non-2xx with a parseable envelope becomes CoreError; unparsable
	// non-2xx is surfaced as-is with a generic code.
	if resp.StatusCode >= 300 {
		ce := &CoreError{Status: resp.StatusCode, Code: "CORE_ERROR", Message: string(b)}
		var env httpx.ErrorBody
		if json.Unmarshal(b, &env) == nil && env.Error.Code != "" {
			ce.Code = env.Error.Code
			ce.Message = env.Error.Message
		}
		if c.observe != nil {
			c.observe(ce, time.Since(start))
		}
		return &Response{Status: resp.StatusCode, Body: b}, ce
	}
	if c.observe != nil {
		c.observe(nil, time.Since(start))
	}
	return &Response{Status: resp.StatusCode, Body: b}, nil
}

// GetJSON/PostJSON/PUTJSON are ergonomic wrappers.
func (c *Client) GetJSON(ctx context.Context, path, requestID string) (*Response, error) {
	return c.Do(ctx, http.MethodGet, path, nil, requestID, "", "")
}

func (c *Client) PostJSON(ctx context.Context, path string, body []byte, requestID, idemKey string) (*Response, error) {
	return c.Do(ctx, http.MethodPost, path, body, requestID, idemKey, "")
}

func (c *Client) PutJSON(ctx context.Context, path string, body []byte, requestID string) (*Response, error) {
	return c.Do(ctx, http.MethodPut, path, body, requestID, "", "")
}

func (c *Client) Delete(ctx context.Context, path, requestID string) (*Response, error) {
	return c.Do(ctx, http.MethodDelete, path, nil, requestID, "", "")
}

// DoAsTenant is Do with the X-GVOS-Tenant header set (the portal
// plane: core's admin key acts for the named tenant).
func (c *Client) DoAsTenant(ctx context.Context, method, path string, body []byte, requestID, idemKey, tenant string) (*Response, error) {
	return c.Do(ctx, method, path, body, requestID, idemKey, tenant)
}

// KeyPrefix returns the loggable prefix of the core API key.
func (c *Client) KeyPrefix() string {
	if len(c.apiKey) > 8 {
		return c.apiKey[:8] + "…"
	}
	return "redacted"
}

// Accessors for the streaming proxy (recording): the raw pieces it
// needs without re-exporting the whole client.
func (c *Client) BaseURL() string         { return c.baseURL }
func (c *Client) APIKey() string          { return c.apiKey }
func (c *Client) HTTPClient() *http.Client { return c.http }

// Healthy probes core /healthz (no auth required there).
func (c *Client) Healthy(ctx context.Context) bool {
	resp, err := c.GetJSON(ctx, "/healthz", "")
	if err != nil || resp.Status != http.StatusOK {
		return false
	}
	return true
}
