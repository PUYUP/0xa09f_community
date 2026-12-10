package authn

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func newTestVerifier(t *testing.T) (*Verifier, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "pub.pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := NewVerifier(path, "a09f-auth", "a09f-api")
	if err != nil {
		t.Fatal(err)
	}
	return v, key
}

func sign(t *testing.T, key any, method jwt.SigningMethod, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func validClaims() jwt.MapClaims {
	now := time.Now()
	return jwt.MapClaims{
		"iss": "a09f-auth", "aud": "a09f-api", "sub": "42",
		"iat": now.Unix(), "exp": now.Add(15 * time.Minute).Unix(),
		"jti": "x", "sid": "y", "token_use": "access",
		"email": "budi@example.com", "staff": false,
	}
}

func TestVerify(t *testing.T) {
	v, key := newTestVerifier(t)

	p, err := v.Verify(sign(t, key, jwt.SigningMethodRS256, validClaims()))
	if err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
	if p.UserID != 42 || p.Email != "budi@example.com" {
		t.Fatalf("unexpected principal: %+v", p)
	}

	reject := map[string]func(jwt.MapClaims){
		"wrong audience":  func(c jwt.MapClaims) { c["aud"] = "someone-else" },
		"wrong issuer":    func(c jwt.MapClaims) { c["iss"] = "evil" },
		"refresh token":   func(c jwt.MapClaims) { c["token_use"] = "refresh" },
		"expired":         func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Hour).Unix() },
		"missing exp":     func(c jwt.MapClaims) { delete(c, "exp") },
		"non-numeric sub": func(c jwt.MapClaims) { c["sub"] = "abc" },
	}
	for name, mutate := range reject {
		t.Run(name, func(t *testing.T) {
			c := validClaims()
			mutate(c)
			if _, err := v.Verify(sign(t, key, jwt.SigningMethodRS256, c)); err == nil {
				t.Fatal("expected rejection")
			}
		})
	}

	t.Run("HS256 with public key as secret", func(t *testing.T) {
		der, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
		if _, err := v.Verify(sign(t, der, jwt.SigningMethodHS256, validClaims())); err == nil {
			t.Fatal("expected algorithm confusion to be rejected")
		}
	})

	t.Run("other signing key", func(t *testing.T) {
		other, _ := rsa.GenerateKey(rand.Reader, 2048)
		if _, err := v.Verify(sign(t, other, jwt.SigningMethodRS256, validClaims())); err == nil {
			t.Fatal("expected signature check to fail")
		}
	})
}
