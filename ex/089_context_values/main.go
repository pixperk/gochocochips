// context.WithValue attaches request-scoped data: a request ID, a trace
// span, the authenticated user. Rules that keep it sane:
//
//  1. Use an UNEXPORTED key type, so no other package can collide with
//     or read your key:  type ctxKey struct{}
//  2. Provide typed accessors (WithUser / UserFrom) instead of exposing keys.
//  3. Never pass optional function parameters through context. If a
//     function needs it to work, make it a real parameter.
//
// net/http, gRPC metadata and OpenTelemetry all use this mechanism.
package main

import (
	"context"
	"fmt"
)

type requestIDKey struct{}
type userKey struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, «requestIDKey{}¦???», id)
}

func RequestID(ctx context.Context) string {
	id, ok := ctx.Value(requestIDKey{}).(string)
	if !ok {
		return "-"
	}
	return id
}

func WithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

func UserFrom(ctx context.Context) (string, bool) {
	u, ok := ctx.Value(«userKey{}¦???»).(string)
	return u, ok
}

func logf(ctx context.Context, msg string) {
	user, ok := UserFrom(ctx)
	if !ok {
		user = "anonymous"
	}
	fmt.Printf("[req=%s user=%s] %s\n", RequestID(ctx), user, msg)
}

func handler(ctx context.Context) {
	logf(ctx, "GET /v1/keys/a")
	ctx = WithUser(ctx, "aswi") // after authentication middleware
	logf(ctx, "authorized")
}

func main() {
	ctx := WithRequestID(context.Background(), "7f3a")
	handler(ctx)
	logf(context.Background(), "background job")

	// A string key from another package cannot see our value: different type.
	fmt.Println(ctx.Value("requestIDKey") == nil)
}
