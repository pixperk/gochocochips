«package auth

import (
	"context"
	"crypto/subtle"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Client is an authenticated caller.
type Client struct {
	Name  string
	Roles []string
}

// Config wires the middleware.
type Config struct {
	Keys  map[string]Client
	Rate  float64
	Burst int
	Now   func() time.Time
}

type ctxKey struct{}

// ClientFrom returns the authenticated client stored by Middleware.
func ClientFrom(ctx context.Context) (Client, bool) {
	c, ok := ctx.Value(ctxKey{}).(Client)
	return c, ok
}

type bucket struct {
	tokens float64
	last   time.Time
}

// Middleware authenticates, authorizes and rate limits.
func Middleware(cfg Config, next http.Handler) http.Handler {
	var mu sync.Mutex
	buckets := map[string]*bucket{}
	allow := func(key string) bool {
		mu.Lock()
		defer mu.Unlock()
		now := cfg.Now()
		b, ok := buckets[key]
		if !ok {
			b = &bucket{tokens: float64(cfg.Burst), last: now}
			buckets[key] = b
		}
		b.tokens = min(float64(cfg.Burst), b.tokens+now.Sub(b.last).Seconds()*cfg.Rate)
		b.last = now
		if b.tokens < 1 {
			return false
		}
		b.tokens--
		return true
	}
	lookup := func(presented string) (Client, string, bool) {
		var found Client
		var foundKey string
		ok := false
		for k, c := range cfg.Keys {
			if subtle.ConstantTimeCompare([]byte(k), []byte(presented)) == 1 {
				found, foundKey, ok = c, k, true
			}
		}
		return found, foundKey, ok
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		presented, hasBearer := strings.CutPrefix(h, "Bearer ")
		client, key, ok := lookup(presented)
		if !hasBearer || presented == "" || !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		need := "write"
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			need = "read"
		}
		if !slices.Contains(client.Roles, need) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if !allow(key) {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "rate limited", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, client)))
	})
}
¦package auth

// Read README.md, then build the middleware here.
»
