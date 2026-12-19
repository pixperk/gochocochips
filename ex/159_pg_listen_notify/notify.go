// Postgres has built-in pub/sub: LISTEN and NOTIFY. A writer runs
//
//	SELECT pg_notify('kv_changes', 'a=1')      (or NOTIFY inside a trigger)
//
// and every connection that ran LISTEN kv_changes receives it, AFTER the
// writer's transaction commits. Cache invalidation and job queue wakeups
// (River uses it to wake workers instantly instead of polling) are the
// classic uses.
//
// Catch: a listener needs ONE dedicated connection that stays checked out
// (pool.Acquire), because notifications arrive on the connection that
// listened. Then conn.Conn().WaitForNotification(ctx) blocks until one
// arrives or ctx ends.
package notify

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Listen subscribes to channel and calls fn for every payload until ctx ends.
// ready is closed once LISTEN has run, so callers know it is safe to publish.
func Listen(ctx context.Context, pool *pgxpool.Pool, channel string, ready chan<- struct{}, fn func(string)) error {
	conn, err := pool.«Acquire(ctx)¦???»
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "LISTEN "+pgx.Identifier{channel}.Sanitize()); err != nil {
		return err
	}
	close(ready)
	for {
		n, err := conn.Conn().«WaitForNotification(ctx)¦???»
		if err != nil {
			return ctx.Err()
		}
		fn(n.Payload)
	}
}

// Publish sends payload to channel. Parameters are safe here (unlike LISTEN's identifier).
func Publish(ctx context.Context, pool *pgxpool.Pool, channel, payload string) error {
	_, err := pool.Exec(ctx, `SELECT pg_notify($1, $2)`, «channel, payload¦???»)
	return err
}
