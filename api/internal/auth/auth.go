// Package auth: argon2id password hashing + JWT issue/verify (FR-PLAT-003).
package auth

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

// Claims mirrors data-structures §2.1.
type Claims struct {
	Sub       string   `json:"sub"`
	Username  string   `json:"username"`
	TenantID  string   `json:"tenant_id,omitempty"` // empty = ops user
	Roles     []string `json:"roles"`
	Perms     []string `json:"perms"`
	JTI       string   `json:"jti"`
	ExpiresAt int64    `json:"exp"`
	IssuedAt  int64    `json:"iat"`
	Issuer    string   `json:"iss"`
}

const issuer = "gvos-console"

// TokenTTL is the access-token lifetime (tech-design: ~8h).
const TokenTTL = 8 * time.Hour

type Manager struct {
	secret []byte
}

func NewManager(secret string) *Manager {
	return &Manager{secret: []byte(secret)}
}

func (m *Manager) Issue(c *Claims) (token string, expiresIn int64, err error) {
	now := time.Now()
	c.ExpiresAt = now.Add(TokenTTL).Unix()
	c.IssuedAt = now.Unix()
	c.Issuer = issuer
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":       c.Sub,
		"username":  c.Username,
		"tenant_id": c.TenantID,
		"roles":     c.Roles,
		"perms":     c.Perms,
		"jti":       c.JTI,
		"exp":       c.ExpiresAt,
		"iat":       c.IssuedAt,
		"iss":       c.Issuer,
	})
	token, err = t.SignedString(m.secret)
	return token, int64(TokenTTL.Seconds()), err
}

func (m *Manager) Verify(tokenStr string) (*Claims, error) {
	tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return m.secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(issuer))
	if err != nil || !tok.Valid {
		return nil, errors.New("invalid token")
	}
	mc, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}
	c := &Claims{}
	if v, ok := mc["sub"].(string); ok {
		c.Sub = v
	}
	if v, ok := mc["username"].(string); ok {
		c.Username = v
	}
	if v, ok := mc["tenant_id"].(string); ok {
		c.TenantID = v
	}
	if v, ok := mc["jti"].(string); ok {
		c.JTI = v
	}
	if arr, ok := mc["roles"].([]any); ok {
		for _, e := range arr {
			if s, ok := e.(string); ok {
				c.Roles = append(c.Roles, s)
			}
		}
	}
	if arr, ok := mc["perms"].([]any); ok {
		for _, e := range arr {
			if s, ok := e.(string); ok {
				c.Perms = append(c.Perms, s)
			}
		}
	}
	return c, nil
}

// BearerFrom extracts the Authorization bearer token (absent → "").
func BearerFrom(r *http.Request) string {
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if strings.HasPrefix(h, prefix) {
		return strings.TrimSpace(strings.TrimPrefix(h, prefix))
	}
	return ""
}

// BearerOrQuery additionally accepts ?access_token= — ONLY for the
// SSE stream (EventSource cannot set headers). Every other route
// must stay header-only so tokens never land in access logs.
func BearerOrQuery(r *http.Request) string {
	if t := BearerFrom(r); t != "" {
		return t
	}
	return r.URL.Query().Get("access_token")
}

// ---------------------------------------------------------------------------
// argon2id (tech-design §6: parameters fixed here, encoded PHC string stored)

const (
	argonMemory  = 64 * 1024 // KiB
	argonTime    = 1
	argonThreads = 2
	argonKeyLen  = 32
	argonSaltLen = 16
)

// HashPassword derives the argon2id PHC-style encoded hash.
func HashPassword(password string) (string, error) {
	salt, err := RandomBytes(argonSaltLen)
	if err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads,
		base64Raw(salt), base64Raw(key)), nil
}

// CheckPassword verifies a password against the encoded hash.
func CheckPassword(password, encoded string) bool {
	// PHC format: $argon2id$v=19$m=...,t=...,p=...$salt$key — split
	// on "$" (Sscanf can't handle two adjacent %s fields).
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	params := strings.Split(strings.TrimPrefix(parts[3], "m="), ",")
	if len(params) != 3 {
		return false
	}
	mem, err := strconv.ParseUint(params[0], 10, 32)
	if err != nil {
		return false
	}
	t, err := strconv.ParseUint(strings.TrimPrefix(params[1], "t="), 10, 32)
	if err != nil {
		return false
	}
	p, err := strconv.ParseUint(strings.TrimPrefix(params[2], "p="), 10, 8)
	if err != nil {
		return false
	}
	salt, err := fromBase64Raw(parts[4])
	if err != nil {
		return false
	}
	want, err := fromBase64Raw(parts[5])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, uint32(t), uint32(mem), uint8(p), uint32(len(want)))
	// subtle.ConstantTimeCompare returns 0 on length mismatch — same
	// semantics as the removed hand-rolled constantTimeEq.
	return subtle.ConstantTimeCompare(got, want) == 1
}
