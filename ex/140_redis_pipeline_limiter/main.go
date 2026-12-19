// A fixed-window rate limiter in Redis: one counter per client per minute.
//
//	key = "rl:<client>:<minute>"     INCR it, and EXPIRE it after the window
//
// Two round trips per request is slow, and doing INCR then EXPIRE as
// separate calls has a bug: if the process dies between them, the key
// never expires and the client is locked out forever. A TRANSACTIONAL
// pipeline (MULTI/EXEC) sends both in one round trip and runs them
// atomically:
//
//	pipe := rdb.TxPipeline()
//	incr := pipe.Incr(ctx, key)
//	pipe.Expire(ctx, key, time.Minute)
//	_, err := pipe.Exec(ctx)
//	incr.Val()   // results are available after Exec
//
// GitHub's API, Stripe and many gateways started with exactly this.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

type Limiter struct {
	rdb   *redis.Client
	limit int64
	now   func() time.Time
}

func (l *Limiter) Allow(ctx context.Context, client string) (bool, int64, error) {
	window := l.now().Unix() / 60
	key := fmt.Sprintf("rl:%s:%d", client, window)
	pipe := l.rdb.«TxPipeline()¦???»
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, time.Minute)
	if _, err := pipe.«Exec(ctx)¦???»; err != nil {
		return false, 0, err
	}
	n := incr.Val()
	return n <= l.limit, «max(0, l.limit-n)¦???», nil
}

func main() {
	mr, _ := miniredis.Run()
	defer mr.Close()
	clock := time.Date(2026, 12, 19, 22, 0, 10, 0, time.UTC)
	l := &Limiter{rdb: redis.NewClient(&redis.Options{Addr: mr.Addr()}), limit: 3, now: func() time.Time { return clock }}
	ctx := context.Background()

	for i := 1; i <= 5; i++ {
		ok, left, err := l.Allow(ctx, "aswi")
		fmt.Printf("req %d allowed=%v remaining=%d err=%v\n", i, ok, left, err)
	}
	ok, _, _ := l.Allow(ctx, "someone-else")
	fmt.Println("other client allowed:", ok)

	clock = clock.Add(time.Minute) // new window
	ok, left, _ := l.Allow(ctx, "aswi")
	fmt.Println("next minute:", ok, left)

	ttl := mr.TTL(fmt.Sprintf("rl:aswi:%d", clock.Unix()/60))
	fmt.Println("key expires on its own:", ttl > 0)
}
