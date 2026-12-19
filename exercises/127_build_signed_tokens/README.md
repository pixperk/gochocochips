# 127 · Build: signed tokens (a mini JWT)  `[build]`

JWTs look like `header.payload.signature`. Strip away the spec and the core
is simple: base64url-encode a JSON payload, sign it with HMAC-SHA256 using
a server secret, and on the way back in, **verify before you trust**.
Most JWT disasters come from skipping a step of the verification:
accepting `alg: none`, comparing signatures with `==`, ignoring expiry.

You will build the core with only the standard library.

## Format

```
base64url(payloadJSON) + "." + base64url(HMAC-SHA256(secret, firstPart))
```

Use `base64.RawURLEncoding` (URL safe, no `=` padding).

## API (in `token.go`, package `token`)

```go
type Claims struct {
    Subject   string   `json:"sub"`
    Roles     []string `json:"roles"`
    ExpiresAt int64    `json:"exp"` // unix seconds
}

var (
    ErrMalformed = errors.New("malformed token")
    ErrSignature = errors.New("invalid signature")
    ErrExpired   = errors.New("token expired")
)

func Sign(secret []byte, c Claims) (string, error)
func Verify(secret []byte, tok string, now time.Time) (Claims, error)
```

## Verify, in this order

1. Split on `.`: there must be exactly 2 non-empty parts, else `ErrMalformed`.
2. Recompute the HMAC over the **first part exactly as received** (the
   encoded string, not re-encoded JSON) and decode the second part.
   A decode failure is `ErrMalformed`.
3. Compare with `hmac.Equal`. Mismatch: `ErrSignature`.
   **Never** parse or trust the payload before this check passes.
4. Decode the payload base64, then JSON. Failure: `ErrMalformed`.
5. If `now.Unix() >= ExpiresAt`, return `ErrExpired`.
6. Return the claims.

Wrap errors if you like (`fmt.Errorf("...: %w", ErrMalformed)`), the
tests use `errors.Is`.

Also: `Sign` must refuse an empty secret (return an error). An empty HMAC
key makes every token forgeable by anyone who knows that fact.

## Done when

All tests pass. Then go read why you should still prefer a vetted library
(like `github.com/golang-jwt/jwt/v5`, which chapter 16 uses) in production:
key rotation, audiences, clock skew, and algorithms you did not think of.
