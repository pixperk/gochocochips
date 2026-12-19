// Comparing secrets with == leaks them through TIMING.
//
// == (and bytes.Equal) stop at the first differing byte. An attacker who
// can measure response times (over many requests, statistics remove the
// noise) learns how many leading bytes they got right, and recovers an
// API key one byte at a time. This has been exploited in practice against
// HMAC checks in real systems.
//
// crypto/subtle.ConstantTimeCompare (and hmac.Equal) look at EVERY byte no
// matter what, so the time does not depend on where the mismatch is.
// It returns 1 for equal, 0 otherwise.
//
// Second habit: compare HASHES of secrets of different lengths, because
// ConstantTimeCompare returns early when the lengths differ.
package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
)

var apiKeyHash = sha256.Sum256([]byte("choco-live-7f3a9c2e"))

// checkKey must not leak timing about the stored key.
func checkKey(presented string) bool {
	h := sha256.Sum256([]byte(presented)) // same length for every input
	return subtle.«ConstantTimeCompare(h[:], apiKeyHash[:]) == 1¦???»
}

// countingEqual shows WHY == leaks: it reports how many bytes it inspected.
func countingEqual(a, b string) (bool, int) {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return false, i + 1
		}
	}
	return len(a) == len(b), min(len(a), len(b))
}

func main() {
	for _, guess := range []string{"x", "choco-live-0", "choco-live-7f3a9c2", "choco-live-7f3a9c2e"} {
		_, work := countingEqual(guess, "choco-live-7f3a9c2e")
		fmt.Printf("%-22s naive compare inspected %2d bytes, accepted=%v\n", guess, work, checkKey(guess))
	}
}
