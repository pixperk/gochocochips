package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func setup(t *testing.T, limit int, window time.Duration) (*Limiter, *fakeClock, *miniredis.Miniredis) {
	mr := miniredis.RunT(t)
	clk := &fakeClock{t: time.UnixMilli(1_700_000_000_000)}
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { rdb.Close() })
	return New(rdb, limit, window, clk.now), clk, mr
}

func TestSlidingWindow(t *testing.T) {
	ctx := context.Background()
	t.Run("allows up to the limit", func(t *testing.T) {
		l, _, _ := setup(t, 3, time.Minute)
		for i := 1; i <= 3; i++ {
			ok, n, err := l.Allow(ctx, "a")
			if err != nil || !ok || n != i {
				t.Fatalf("request %d: ok=%v n=%d err=%v", i, ok, n, err)
			}
		}
		ok, n, _ := l.Allow(ctx, "a")
		if ok || n != 3 {
			t.Fatalf("4th: ok=%v n=%d, want denied with count 3", ok, n)
		}
	})
	t.Run("denied requests are not recorded", func(t *testing.T) {
		l, clk, _ := setup(t, 2, time.Minute)
		l.Allow(ctx, "a")
		l.Allow(ctx, "a")
		for range 5 {
			l.Allow(ctx, "a")
		}
		clk.t = clk.t.Add(61 * time.Second)
		if ok, n, _ := l.Allow(ctx, "a"); !ok || n != 1 {
			t.Fatalf("after the window: ok=%v n=%d, denied requests must not fill the log", ok, n)
		}
	})
	t.Run("window slides", func(t *testing.T) {
		l, clk, _ := setup(t, 2, 10*time.Second)
		l.Allow(ctx, "a") // t=0
		clk.t = clk.t.Add(6 * time.Second)
		l.Allow(ctx, "a") // t=6
		clk.t = clk.t.Add(3 * time.Second)
		if ok, _, _ := l.Allow(ctx, "a"); ok {
			t.Fatal("t=9: two requests in the last 10s, must deny")
		}
		clk.t = clk.t.Add(2 * time.Second) // t=11: the t=0 request slid out
		if ok, n, _ := l.Allow(ctx, "a"); !ok || n != 2 {
			t.Fatalf("t=11: ok=%v n=%d, want allowed with 2", ok, n)
		}
	})
	t.Run("same millisecond counts twice", func(t *testing.T) {
		l, _, _ := setup(t, 5, time.Minute)
		l.Allow(ctx, "a")
		if _, n, _ := l.Allow(ctx, "a"); n != 2 {
			t.Fatalf("n = %d; members must be unique even in the same millisecond", n)
		}
	})
	t.Run("keys are independent", func(t *testing.T) {
		l, _, _ := setup(t, 1, time.Minute)
		l.Allow(ctx, "a")
		if ok, _, _ := l.Allow(ctx, "b"); !ok {
			t.Fatal("key b limited by key a")
		}
	})
	t.Run("uses sorted set with ttl", func(t *testing.T) {
		l, _, mr := setup(t, 3, 30*time.Second)
		l.Allow(ctx, "x")
		if !mr.Exists("sw:x") {
			t.Fatal("expected a key named sw:x")
		}
		if typ := mr.Type("sw:x"); typ != "zset" {
			t.Fatalf("sw:x is a %s, want zset", typ)
		}
		if ttl := mr.TTL("sw:x"); ttl <= 0 || ttl > 30*time.Second {
			t.Fatalf("ttl = %v, want (0, 30s]", ttl)
		}
	})
}
