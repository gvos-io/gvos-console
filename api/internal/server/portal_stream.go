// Portal CDR live stream proxy (FR-PORTAL-002 optional / P2).
// Browser opens WS to console; BFF upgrades and dials core
// /v1/tenant/cdr-stream with the server-side API key + X-GVOS-Tenant.
package server

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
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

	coreConn, err := net.DialTimeout("tcp", hostPort(a.cfg.CoreBaseURL), 5*time.Second)
	if err != nil {
		httpx.CoreUnavailable(w, err)
		return
	}
	defer coreConn.Close()

	host := hostOnly(a.cfg.CoreBaseURL)
	wsKey := base64.StdEncoding.EncodeToString([]byte(uuidish()))
	req := fmt.Sprintf("GET /v1/tenant/cdr-stream HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\nAuthorization: Bearer %s\r\nX-GVOS-Tenant: %s\r\nX-Request-Id: %s\r\n\r\n",
		host, wsKey, a.cfg.CoreAPIKey, claims.TenantID, httpx.RequestIDFrom(r.Context()))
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

func hostPort(base string) string {
	u := strings.TrimPrefix(strings.TrimPrefix(base, "https://"), "http://")
	if !strings.Contains(u, ":") {
		if strings.HasPrefix(base, "https://") {
			return u + ":443"
		}
		return u + ":80"
	}
	return u
}

func hostOnly(base string) string {
	u := strings.TrimPrefix(strings.TrimPrefix(base, "https://"), "http://")
	if i := strings.Index(u, "/"); i >= 0 {
		u = u[:i]
	}
	return u
}

func uuidish() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
