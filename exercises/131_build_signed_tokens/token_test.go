package token

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

var (
	secret = []byte("a-long-random-server-secret")
	now    = time.Unix(1_800_000_000, 0)
	claims = Claims{Subject: "aswi", Roles: []string{"read", "write"}, ExpiresAt: now.Add(time.Hour).Unix()}
)

func TestTokens(t *testing.T) {
	t.Run("round trip", func(t *testing.T) {
		tok, err := Sign(secret, claims)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Verify(secret, tok, now)
		if err != nil || got.Subject != "aswi" || !slices.Equal(got.Roles, claims.Roles) {
			t.Fatalf("got %+v, %v", got, err)
		}
	})
	t.Run("format", func(t *testing.T) {
		tok, _ := Sign(secret, claims)
		if strings.Count(tok, ".") != 1 || strings.ContainsAny(tok, "=+/") {
			t.Fatalf("token %q should be two base64url parts without padding", tok)
		}
	})
	t.Run("wrong key", func(t *testing.T) {
		tok, _ := Sign(secret, claims)
		if _, err := Verify([]byte("other-secret"), tok, now); !errors.Is(err, ErrSignature) {
			t.Fatalf("err = %v, want ErrSignature", err)
		}
	})
	t.Run("tampered payload", func(t *testing.T) {
		tok, _ := Sign(secret, claims)
		sig := strings.Split(tok, ".")[1]
		evil := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"admin","roles":["admin"],"exp":9999999999}`))
		if _, err := Verify(secret, evil+"."+sig, now); !errors.Is(err, ErrSignature) {
			t.Fatalf("err = %v, want ErrSignature", err)
		}
	})
	t.Run("signature checked before payload is parsed", func(t *testing.T) {
		junk := base64.RawURLEncoding.EncodeToString([]byte("not json at all"))
		if _, err := Verify(secret, junk+".AAAA", now); !errors.Is(err, ErrSignature) {
			t.Fatalf("an unsigned junk payload must fail the signature check first, got %v", err)
		}
		m := hmac.New(sha256.New, secret)
		m.Write([]byte(junk))
		signedJunk := junk + "." + base64.RawURLEncoding.EncodeToString(m.Sum(nil))
		if _, err := Verify(secret, signedJunk, now); !errors.Is(err, ErrMalformed) {
			t.Fatalf("a correctly signed non-JSON payload is malformed, got %v", err)
		}
	})
	t.Run("expired", func(t *testing.T) {
		tok, _ := Sign(secret, claims)
		if _, err := Verify(secret, tok, now.Add(2*time.Hour)); !errors.Is(err, ErrExpired) {
			t.Fatalf("err = %v, want ErrExpired", err)
		}
		if _, err := Verify(secret, tok, time.Unix(claims.ExpiresAt, 0)); !errors.Is(err, ErrExpired) {
			t.Fatal("a token is expired AT its exp second")
		}
	})
	t.Run("malformed", func(t *testing.T) {
		for _, bad := range []string{"", "abc", "a.b.c", ".sig", "payload.", "!!!.???"} {
			if _, err := Verify(secret, bad, now); !errors.Is(err, ErrMalformed) {
				t.Errorf("Verify(%q) = %v, want ErrMalformed", bad, err)
			}
		}
	})
	t.Run("alg none style attack", func(t *testing.T) {
		tok, _ := Sign(secret, claims)
		payload := strings.Split(tok, ".")[0]
		if _, err := Verify(secret, payload+".", now); err == nil {
			t.Fatal("a token without a signature must never verify")
		}
	})
	t.Run("empty secret refused", func(t *testing.T) {
		if _, err := Sign(nil, claims); err == nil {
			t.Fatal("Sign with an empty secret must fail")
		}
	})
}
