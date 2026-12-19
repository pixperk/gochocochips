package auth

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func setup() (http.Handler, *clock) {
	clk := &clock{t: time.Unix(1_700_000_000, 0)}
	cfg := Config{
		Keys: map[string]Client{
			"key-admin":  {Name: "admin", Roles: []string{"read", "write"}},
			"key-reader": {Name: "dashboard", Roles: []string{"read"}},
		},
		Rate: 2, Burst: 3, Now: clk.now,
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := ClientFrom(r.Context())
		if !ok {
			http.Error(w, "no client in context", 500)
			return
		}
		fmt.Fprint(w, "hello "+c.Name)
	})
	return Middleware(cfg, next), clk
}

func do(h http.Handler, method, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/v1/keys/a", nil)
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAuth(t *testing.T) {
	t.Run("valid key passes and sets context", func(t *testing.T) {
		h, _ := setup()
		rec := do(h, "GET", "Bearer key-reader")
		if rec.Code != 200 || rec.Body.String() != "hello dashboard" {
			t.Fatalf("got %d %q", rec.Code, rec.Body.String())
		}
	})
	t.Run("401 cases", func(t *testing.T) {
		h, _ := setup()
		for _, a := range []string{"", "key-admin", "Basic key-admin", "Bearer nope", "Bearer "} {
			rec := do(h, "GET", a)
			if rec.Code != 401 || rec.Header().Get("WWW-Authenticate") != "Bearer" {
				t.Errorf("Authorization %q: %d %q, want 401 with WWW-Authenticate: Bearer", a, rec.Code, rec.Header().Get("WWW-Authenticate"))
			}
		}
	})
	t.Run("403 for missing role", func(t *testing.T) {
		h, _ := setup()
		if rec := do(h, "PUT", "Bearer key-reader"); rec.Code != 403 {
			t.Fatalf("reader PUT: %d, want 403", rec.Code)
		}
		if rec := do(h, "DELETE", "Bearer key-admin"); rec.Code != 200 {
			t.Fatalf("admin DELETE: %d, want 200", rec.Code)
		}
		if rec := do(h, "HEAD", "Bearer key-reader"); rec.Code != 200 {
			t.Fatalf("reader HEAD: %d, want 200", rec.Code)
		}
	})
	t.Run("burst then 429", func(t *testing.T) {
		h, _ := setup()
		for i := range 3 {
			if rec := do(h, "GET", "Bearer key-admin"); rec.Code != 200 {
				t.Fatalf("request %d: %d", i+1, rec.Code)
			}
		}
		rec := do(h, "GET", "Bearer key-admin")
		if rec.Code != 429 || rec.Header().Get("Retry-After") != "1" {
			t.Fatalf("4th request: %d retry-after=%q, want 429 and 1", rec.Code, rec.Header().Get("Retry-After"))
		}
	})
	t.Run("refills over time", func(t *testing.T) {
		h, clk := setup()
		for range 3 {
			do(h, "GET", "Bearer key-admin")
		}
		clk.add(500 * time.Millisecond) // rate 2/s: one token back
		if rec := do(h, "GET", "Bearer key-admin"); rec.Code != 200 {
			t.Fatalf("after 500ms: %d, want 200", rec.Code)
		}
		if rec := do(h, "GET", "Bearer key-admin"); rec.Code != 429 {
			t.Fatalf("second after 500ms: %d, want 429", rec.Code)
		}
		clk.add(time.Hour)
		ok := 0
		for range 10 {
			if do(h, "GET", "Bearer key-admin").Code == 200 {
				ok++
			}
		}
		if ok != 3 {
			t.Fatalf("after a long idle period %d allowed, want burst=3 (bucket must cap)", ok)
		}
	})
	t.Run("buckets are per key", func(t *testing.T) {
		h, _ := setup()
		for range 5 {
			do(h, "GET", "Bearer key-admin")
		}
		if rec := do(h, "GET", "Bearer key-reader"); rec.Code != 200 {
			t.Fatalf("reader limited by admin's traffic: %d", rec.Code)
		}
	})
	t.Run("rejected requests do not cost tokens", func(t *testing.T) {
		h, _ := setup()
		for range 10 {
			do(h, "PUT", "Bearer key-reader") // 403s
		}
		for i := range 3 {
			if rec := do(h, "GET", "Bearer key-reader"); rec.Code != 200 {
				t.Fatalf("request %d after 403s: %d; forbidden requests must not use the bucket", i+1, rec.Code)
			}
		}
	})
	t.Run("concurrent", func(t *testing.T) {
		h, _ := setup()
		var ok atomic.Int32
		var wg sync.WaitGroup
		for range 50 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if do(h, "GET", "Bearer key-admin").Code == 200 {
					ok.Add(1)
				}
			}()
		}
		wg.Wait()
		if ok.Load() != 3 {
			t.Fatalf("%d concurrent requests allowed, want exactly the burst (3)", ok.Load())
		}
	})
}
