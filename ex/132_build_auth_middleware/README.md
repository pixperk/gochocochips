# 132 · Build: authentication, authorization and rate limiting  `[build]`

Time to lock chocodb's front door. Build an HTTP middleware that does the
three things every API gateway does, in the right order:

1. **Authentication** (who are you?): an API key in
   `Authorization: Bearer <key>`.
2. **Authorization** (are you allowed?): role based. Reads need the
   `read` role, writes need `write`. Kubernetes RBAC is a far bigger
   version of the same idea.
3. **Rate limiting** (not so fast): a token bucket **per API key**, so one
   noisy client cannot starve the rest.

## API (in `auth.go`, package `auth`)

```go
type Client struct {
    Name  string
    Roles []string
}

type Config struct {
    Keys  map[string]Client       // API key -> client
    Rate  float64                 // tokens added per second, per key
    Burst int                     // bucket size
    Now   func() time.Time        // injected clock (tests move time)
}

func Middleware(cfg Config, next http.Handler) http.Handler
func ClientFrom(ctx context.Context) (Client, bool)
```

## Rules

1. Missing header, wrong scheme (not `Bearer `), or unknown key:
   **401 Unauthorized** with header `WWW-Authenticate: Bearer`.
   Look up keys so that the comparison does not leak timing: iterate over
   all configured keys and compare each with `subtle.ConstantTimeCompare`
   (or compare SHA-256 hashes). Do not short-circuit on the first match
   index in a way that changes the amount of work.
2. Method `GET` or `HEAD` needs role `read`; anything else needs `write`.
   Missing role: **403 Forbidden**. (401 means "I do not know you",
   403 means "I know you, and no".)
3. Rate limit per key: each key has its own bucket, starting full at
   `Burst` tokens, refilled continuously at `Rate` tokens per second
   (compute from elapsed time using `cfg.Now()`, no goroutines, no
   tickers). Each allowed request costs 1 token. Empty bucket:
   **429 Too Many Requests** with header `Retry-After: 1`.
   Order matters: unauthenticated or forbidden requests must NOT consume
   tokens.
4. On success, store the `Client` in the request context (use a private
   key type) so handlers can call `ClientFrom(r.Context())`, then call
   `next`.
5. Safe for concurrent requests (protect the buckets with a mutex).

Error bodies can be plain text, the tests only check status codes and
headers.

## Done when

All tests pass under `-race`.
