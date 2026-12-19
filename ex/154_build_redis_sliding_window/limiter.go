«package limiter

import (
	"context"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

// Limiter is a sliding-window-log rate limiter.
type Limiter struct {
	rdb    *redis.Client
	limit  int
	window time.Duration
	now    func() time.Time
	seq    atomic.Int64
}

// New creates a limiter.
func New(rdb *redis.Client, limit int, window time.Duration, now func() time.Time) *Limiter {
	return &Limiter{rdb: rdb, limit: limit, window: window, now: now}
}

// Allow records a request if it fits.
func (l *Limiter) Allow(ctx context.Context, key string) (bool, int, error) {
	k := "sw:" + key
	now := l.now().UnixMilli()
	cutoff := now - l.window.Milliseconds()
	pipe := l.rdb.TxPipeline()
	pipe.ZRemRangeByScore(ctx, k, "-inf", strconv.FormatInt(cutoff, 10))
	card := pipe.ZCard(ctx, k)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, 0, err
	}
	n := int(card.Val())
	if n >= l.limit {
		return false, n, nil
	}
	member := fmt.Sprintf("%d-%d", now, l.seq.Add(1))
	pipe = l.rdb.TxPipeline()
	pipe.ZAdd(ctx, k, redis.Z{Score: float64(now), Member: member})
	pipe.PExpire(ctx, k, l.window)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, n, err
	}
	return true, n + 1, nil
}
¦package limiter

// Read README.md, then build the limiter here.
»
