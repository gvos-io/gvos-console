package server

import (
	"encoding/base64"
	"testing"
)

// TestCoreWSTarget covers the dialer-selection logic for the portal WS
// proxy: https/wss upstreams must be flagged for TLS with the URL host
// as server name, http/ws stays plaintext, default ports follow the
// scheme, explicit ports and paths are preserved/stripped correctly.
func TestCoreWSTarget(t *testing.T) {
	cases := []struct {
		base    string
		addr    string
		hostHdr string
		sni     string
		useTLS  bool
	}{
		{"https://core.example.com", "core.example.com:443", "core.example.com", "core.example.com", true},
		{"wss://core.example.com", "core.example.com:443", "core.example.com", "core.example.com", true},
		{"https://core.example.com:8443/base", "core.example.com:8443", "core.example.com:8443", "core.example.com", true},
		{"wss://core.example.com:9443/cdr", "core.example.com:9443", "core.example.com:9443", "core.example.com", true},
		{"http://core.example.com", "core.example.com:80", "core.example.com", "core.example.com", false},
		{"ws://core.example.com", "core.example.com:80", "core.example.com", "core.example.com", false},
		{"http://10.0.0.5:9000/base", "10.0.0.5:9000", "10.0.0.5:9000", "10.0.0.5", false},
		{"https://[fd00::1]:8443", "[fd00::1]:8443", "[fd00::1]:8443", "fd00::1", true},
		{"https://[fd00::1]", "[fd00::1]:443", "[fd00::1]", "fd00::1", true},
	}
	for _, c := range cases {
		addr, hostHdr, sni, useTLS, err := coreWSTarget(c.base)
		if err != nil {
			t.Fatalf("coreWSTarget(%q): unexpected error %v", c.base, err)
		}
		if addr != c.addr {
			t.Errorf("coreWSTarget(%q) addr = %q, want %q", c.base, addr, c.addr)
		}
		if hostHdr != c.hostHdr {
			t.Errorf("coreWSTarget(%q) hostHdr = %q, want %q", c.base, hostHdr, c.hostHdr)
		}
		if sni != c.sni {
			t.Errorf("coreWSTarget(%q) serverName = %q, want %q", c.base, sni, c.sni)
		}
		if useTLS != c.useTLS {
			t.Errorf("coreWSTarget(%q) useTLS = %v, want %v", c.base, useTLS, c.useTLS)
		}
	}
}

func TestCoreWSTargetRejectsInvalid(t *testing.T) {
	for _, base := range []string{"", "core.example.com", "://bad", "http://"} {
		if _, _, _, _, err := coreWSTarget(base); err == nil {
			t.Errorf("coreWSTarget(%q): expected error, got nil", base)
		}
	}
}

// TestSecWebSocketKey: RFC 6455 §4.1 — 16 random octets, base64-encoded
// (24 padded chars), unpredictable: two calls must not collide.
func TestSecWebSocketKey(t *testing.T) {
	k1, err := secWebSocketKey()
	if err != nil {
		t.Fatalf("secWebSocketKey: %v", err)
	}
	raw, err := base64.StdEncoding.DecodeString(k1)
	if err != nil {
		t.Fatalf("key is not valid base64: %v", err)
	}
	if len(raw) != 16 {
		t.Fatalf("key decodes to %d bytes, want 16", len(raw))
	}
	k2, err := secWebSocketKey()
	if err != nil {
		t.Fatalf("secWebSocketKey: %v", err)
	}
	if k1 == k2 {
		t.Errorf("two consecutive keys are identical (%q) — not random", k1)
	}
}
