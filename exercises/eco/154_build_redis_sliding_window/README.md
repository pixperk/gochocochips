# 154 · Build: a sliding-window rate limiter in Redis  `[build]`

Exercise 152's fixed window has a flaw: a client can send `limit` requests
at 12:00:59 and another `limit` at 12:01:00, double the rate in two
seconds. A **sliding window log** fixes it: remember the timestamp of
every request in the last window, and count those.

A Redis **sorted set** is perfect for this. Each member has a score; use
the timestamp as the score:

```
ZREMRANGEBYSCORE key -inf (now - window)   drop entries older than the window
ZCARD key                                  how many remain
ZADD key now member                        record this request
PEXPIRE key window                         let idle keys disappear
```

Cloudflare and many API gateways use this or a cheaper approximation.

## API (in `limiter.go`, package `limiter`)

```go
type Limiter struct { /* your fields */ }

func New(rdb *redis.Client, limit int, window time.Duration, now func() time.Time) *Limiter

// Allow records a request for key if it fits in the window.
// It returns whether it was allowed and how many requests are now in the window.
func (l *Limiter) Allow(ctx context.Context, key string) (bool, int, error)
```

## Rules

1. Keys in Redis are `"sw:" + key`.
2. Scores are **milliseconds** since the Unix epoch (`now().UnixMilli()`).
3. Steps, in ONE transactional pipeline (`TxPipeline`):
   remove everything with score `<= now - window`, then `ZCARD`.
   After `Exec`, if the count is already `>= limit`, deny: return
   `false, count, nil` and do **not** record the request.
4. Otherwise record it with a second pipeline: `ZADD` with score now and a
   **unique member** (two requests in the same millisecond must both
   count: use the timestamp plus a counter or random suffix), then
   `PEXPIRE key window`. Return `true, count+1, nil`.
5. Different keys are independent.

(Bonus, ungraded: steps 3 and 4 as two round trips have a small race
between concurrent requests. A Lua script makes it one atomic step. Try it
once the tests pass.)

The tests use miniredis and an injected clock.

## Done when

All tests pass.
