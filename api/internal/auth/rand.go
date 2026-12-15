package auth

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
)

// RandomBytes returns n bytes from crypto/rand. Exported so callers
// outside the package (e.g. the console temp-password generator) draw
// secrets from the same unpredictable source.
func RandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	return b, nil
}

func base64Raw(b []byte) string { return base64.RawStdEncoding.EncodeToString(b) }

func fromBase64Raw(s string) ([]byte, error) { return base64.RawStdEncoding.DecodeString(s) }

// dummyHash is a fixed argon2id hash of an unguessable random value.
// Login failure paths verify against it so user-not-found costs the
// same ~80ms as user-found (username enumeration via timing).
var (
	dummyOnce sync.Once
	dummy     string
)

func DummyHash() string {
	dummyOnce.Do(func() {
		h, err := HashPassword("gvos-dummy-" + base64Raw(mustRandom(16)))
		if err != nil {
			panic(err) // crypto/rand failure at first use = process is broken
		}
		dummy = h
	})
	return dummy
}

func mustRandom(n int) []byte {
	b, err := RandomBytes(n)
	if err != nil {
		panic(err)
	}
	return b
}
