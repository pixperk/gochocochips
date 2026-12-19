// Inserting 10,000 rows one INSERT at a time means 10,000 network round
// trips. Two faster ways with pgx:
//
//  1. BATCH: queue many statements, send them in ONE round trip.
//     b := &pgx.Batch{}; b.Queue(sql, args...) ...
//     br := pool.SendBatch(ctx, b); defer br.Close()   // Close reads all results
//
//  2. COPY: Postgres' bulk-load protocol, usually the fastest by far.
//     pool.CopyFrom(ctx, pgx.Identifier{"kv"}, []string{"key","value"}, pgx.CopyFromRows(rows))
//
// Batches can mix statement types and return results; COPY only loads.
// A Raft snapshot restore or a data import is COPY territory.
package bulk

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// InsertBatch inserts pairs in one round trip and returns the inserted row count.
func InsertBatch(ctx context.Context, pool *pgxpool.Pool, table string, pairs [][2]string) (int64, error) {
	b := &pgx.Batch{}
	q := fmt.Sprintf(`INSERT INTO %s (key, value) VALUES ($1, $2)`, pgx.Identifier{table}.Sanitize())
	for _, p := range pairs {
		b.«Queue(q, p[0], p[1])¦???»
	}
	br := pool.SendBatch(ctx, b)
	defer br.Close()
	var total int64
	for range pairs {
		tag, err := br.Exec()
		if err != nil {
			return total, err
		}
		total += tag.RowsAffected()
	}
	return total, nil
}

// CopyIn bulk-loads pairs with COPY and returns the row count.
func CopyIn(ctx context.Context, pool *pgxpool.Pool, table string, pairs [][2]string) (int64, error) {
	rows := make([][]any, len(pairs))
	for i, p := range pairs {
		rows[i] = []any{p[0], p[1]}
	}
	return pool.«CopyFrom(ctx, pgx.Identifier{table}, []string{"key", "value"}, pgx.CopyFromRows(rows))¦???»
}
