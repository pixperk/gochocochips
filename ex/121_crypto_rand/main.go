// math/rand is for simulations and jitter. It is PREDICTABLE: with the
// same seed you get the same "random" numbers, and an attacker who sees a
// few outputs can often predict the rest. Never use it for session IDs,
// API keys, password reset tokens, CSRF tokens or nonces.
//
// crypto/rand reads from the operating system's CSPRNG. For a token:
// 32 random bytes (256 bits), encoded as URL-safe base64 without padding.
//
//	b := make([]byte, 32)
//	rand.Read(b)     // crypto/rand; since Go 1.24 it never fails in practice
//	tok := base64.RawURLEncoding.EncodeToString(b)
//
// This session token generator is seeded with the server start time. An
// attacker who knows roughly when the server booted can brute force it.
package main

import (
	«"crypto/rand"¦"math/rand"»
	"encoding/base64"
	"fmt"
)

func newSessionToken() string {
	b := make([]byte, «32¦8»)
	if _, err := rand.Read(b); err != nil {
		panic(err) // the OS has no randomness: nothing safe to do
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func main() {
	seen := map[string]bool{}
	for range 1000 {
		seen[newSessionToken()] = true
	}
	t := newSessionToken()
	fmt.Println("token length:", len(t))
	fmt.Println("all unique:", len(seen) == 1000)
	fmt.Println("url safe:", base64.RawURLEncoding.EncodeToString([]byte{0xfb, 0xff}))
}
