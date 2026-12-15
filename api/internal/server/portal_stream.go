// Portal CDR live stream proxy (FR-PORTAL-002 optional / P2).
// Browser opens WS to console; BFF upgrades and dials core
// /v1/tenant/cdr-stream with the server-side API key + X-GVOS-Tenant.
package server

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gvos-io/gvos-console/api/internal/httpx"
	"github.com/gvos-io/gvos-console/api/internal/rbac"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// portalCDRStream: GET /api/v1/portal/cdr-stream (WebSocket).
func (a *App) portalCDRStream(w http.ResponseWriter, r *http.Request) {
	claims := rbac.ClaimsFrom(r)
	if claims == nil || claims.TenantID == "" {
		httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "tenant required")
		return
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		httpx.Error(w, http.StatusBadRequest, "BAD_REQUEST", "websocket upgrade required")
		return
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "hijack unsupported")
		return
	}

	addr, hostHdr, serverName, useTLS, err := coreWSTarget(a.cfg.CoreBaseURL)
	if err != nil {
		httpx.Error(w, http.StatusBadGateway, "CORE_ERROR", "invalid GVOS_CORE_BASE_URL")
		return
	}
	// https/wss core must be dialed over TLS; the old code always opened
	// a plaintext TCP connection regardless of the configured scheme.
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	var coreConn net.Conn
	if useTLS {
		tlsDialer := &tls.Dialer{
			NetDialer: dialer,
			Config:    &tls.Config{ServerName: serverName},
		}
		coreConn, err = tlsDialer.DialContext(context.Background(), "tcp", addr)
	} else {
		coreConn, err = dialer.DialContext(context.Background(), "tcp", addr)
	}
	if err != nil {
		httpx.CoreUnavailable(w, err)
		return
	}
	defer coreConn.Close()

	wsKey, err := secWebSocketKey()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "INTERNAL", "websocket key generation failed")
		return
	}
	req := fmt.Sprintf("GET /v1/tenant/cdr-stream HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\nAuthorization: Bearer %s\r\nX-GVOS-Tenant: %s\r\nX-Request-Id: %s\r\n\r\n",
		hostHdr, wsKey, a.cfg.CoreAPIKey, claims.TenantID, httpx.RequestIDFrom(r.Context()))
	if _, err := coreConn.Write([]byte(req)); err != nil {
		httpx.CoreUnavailable(w, err)
		return
	}
	br := bufio.NewReader(coreConn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		httpx.Error(w, http.StatusBadGateway, "CORE_ERROR", "core websocket upgrade failed")
		return
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			httpx.Error(w, http.StatusBadGateway, "CORE_ERROR", "core websocket headers failed")
			return
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}

	clientConn, bufrw, err := hj.Hijack()
	if err != nil {
		return
	}
	defer clientConn.Close()

	accept := wsAcceptKey(key)
	_, _ = bufrw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n\r\n")
	_ = bufrw.Flush()

	errc := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(clientConn, br)
		errc <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(coreConn, clientConn)
		errc <- struct{}{}
	}()
	<-errc
}

func wsAcceptKey(key string) string {
	h := sha1.New()
	_, _ = h.Write([]byte(key + wsGUID))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// coreWSTarget resolves GVOS_CORE_BASE_URL into the dial address, the
// Host header value, the TLS server name and whether the upstream must
// be reached over TLS (https/wss). Exported-scheme handling replaces
// the old string-trimming helpers, which ignored the scheme entirely
// and mis-parsed URLs carrying a path.
func coreWSTarget(baseURL string) (addr, hostHdr, serverName string, useTLS bool, err error) {
	u, perr := url.Parse(baseURL)
	if perr != nil || u.Host == "" {
		return "", "", "", false, fmt.Errorf("invalid core base URL %q", baseURL)
	}
	useTLS = u.Scheme == "https" || u.Scheme == "wss"
	port := u.Port()
	if port == "" {
		port = "80"
		if useTLS {
			port = "443"
		}
	}
	return net.JoinHostPort(u.Hostname(), port), u.Host, u.Hostname(), useTLS, nil
}

// secWebSocketKey builds the handshake nonce: 16 octets freshly
// selected from crypto/rand, base64-encoded (RFC 6455 §4.1). The old
// "uuidish" value was the current nanosecond timestamp — predictable
// and low-entropy.
func secWebSocketKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}
