«package token

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Claims is the token payload.
type Claims struct {
	Subject   string   `json:"sub"`
	Roles     []string `json:"roles"`
	ExpiresAt int64    `json:"exp"`
}

var (
	ErrMalformed = errors.New("malformed token")
	ErrSignature = errors.New("invalid signature")
	ErrExpired   = errors.New("token expired")
)

var enc = base64.RawURLEncoding

func mac(secret []byte, msg string) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(msg))
	return m.Sum(nil)
}

// Sign produces payload.signature.
func Sign(secret []byte, c Claims) (string, error) {
	if len(secret) == 0 {
		return "", errors.New("token: empty secret")
	}
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	p := enc.EncodeToString(b)
	return p + "." + enc.EncodeToString(mac(secret, p)), nil
}

// Verify checks the signature first, then decodes and checks expiry.
func Verify(secret []byte, tok string, now time.Time) (Claims, error) {
	parts := strings.Split(tok, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return Claims{}, ErrMalformed
	}
	sig, err := enc.DecodeString(parts[1])
	if err != nil {
		return Claims{}, fmt.Errorf("signature: %w", ErrMalformed)
	}
	if !hmac.Equal(sig, mac(secret, parts[0])) {
		return Claims{}, ErrSignature
	}
	raw, err := enc.DecodeString(parts[0])
	if err != nil {
		return Claims{}, fmt.Errorf("payload: %w", ErrMalformed)
	}
	var c Claims
	if err := json.Unmarshal(raw, &c); err != nil {
		return Claims{}, fmt.Errorf("payload json: %w", ErrMalformed)
	}
	if now.Unix() >= c.ExpiresAt {
		return Claims{}, ErrExpired
	}
	return c, nil
}
¦package token

// Read README.md, then build Sign and Verify here.
»
