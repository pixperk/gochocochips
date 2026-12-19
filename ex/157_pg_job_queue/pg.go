// A job queue in plain Postgres, the trick behind River, Que, Oban and
// GoodJob: FOR UPDATE SKIP LOCKED.
//
// Many workers run the same query. FOR UPDATE locks the row a worker
// picks; SKIP LOCKED makes the others skip rows locked by someone else
// instead of WAITING for them. So N workers grab N different jobs at once
// with no coordination service at all, and a crashed worker's transaction
// rolls back, returning its job to the queue.
//
//	UPDATE jobs SET status = 'running'
//	WHERE id = (
//	    SELECT id FROM jobs WHERE status = 'queued'
//	    ORDER BY id
//	    FOR UPDATE SKIP LOCKED
//	    LIMIT 1)
//	RETURNING id, payload
package pg

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrEmpty = errors.New("queue empty")

type Queue struct {
	pool  *pgxpool.Pool
	table string
}

func (q *Queue) t() string { return pgx.Identifier{q.table}.Sanitize() }

func (q *Queue) Setup(ctx context.Context) error {
	_, err := q.pool.Exec(ctx, fmt.Sprintf(`CREATE TABLE %s (
		id BIGSERIAL PRIMARY KEY,
		payload TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'queued',
		worker TEXT)`, q.t()))
	return err
}

func (q *Queue) Enqueue(ctx context.Context, payload string) error {
	_, err := q.pool.Exec(ctx, fmt.Sprintf(`INSERT INTO %s (payload) VALUES ($1)`, q.t()), payload)
	return err
}

// Dequeue claims the oldest queued job for worker.
func (q *Queue) Dequeue(ctx context.Context, worker string) (int64, string, error) {
	var id int64
	var payload string
	err := q.pool.QueryRow(ctx, fmt.Sprintf(`
		UPDATE %[1]s SET status = 'running', worker = $1
		WHERE id = (
			SELECT id FROM %[1]s WHERE status = «'queued'¦'???'»
			ORDER BY id
			FOR UPDATE «SKIP LOCKED¦»
			LIMIT 1)
		RETURNING id, payload`, q.t()), worker).Scan(&id, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", «ErrEmpty¦???»
	}
	return id, payload, err
}

func (q *Queue) Complete(ctx context.Context, id int64) error {
	_, err := q.pool.Exec(ctx, fmt.Sprintf(`UPDATE %s SET status = 'done' WHERE id = $1`, q.t()), id)
	return err
}

func (q *Queue) Count(ctx context.Context, status string) (int, error) {
	var n int
	err := q.pool.QueryRow(ctx, fmt.Sprintf(`SELECT count(*) FROM %s WHERE status = $1`, q.t()), status).Scan(&n)
	return n, err
}
