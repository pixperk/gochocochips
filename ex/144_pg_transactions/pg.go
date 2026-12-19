// Transactions: all or nothing. The Go idiom guarantees you never leave
// a transaction open, even on an early return or panic:
//
//	tx, err := pool.Begin(ctx)
//	if err != nil { return err }
//	defer tx.Rollback(ctx)      // a no-op if Commit already succeeded
//	... tx.Exec / tx.QueryRow ...
//	return tx.Commit(ctx)
//
// Moving money between two accounts needs row locks: SELECT ... FOR UPDATE
// locks the rows until the transaction ends, so two concurrent transfers
// cannot both read the old balance (a lost update).
//
// And exercise 094 strikes again: lock rows in a CONSISTENT ORDER (by id),
// or transfers in opposite directions deadlock. Postgres detects deadlocks
// and kills one transaction, which is better than hanging, but still an error.
package pg

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInsufficientFunds = errors.New("insufficient funds")

type Bank struct {
	pool  *pgxpool.Pool
	table string
}

func (b *Bank) t() string { return pgx.Identifier{b.table}.Sanitize() }

func (b *Bank) Setup(ctx context.Context, balances map[int64]int64) error {
	if _, err := b.pool.Exec(ctx, fmt.Sprintf(`CREATE TABLE %s (id BIGINT PRIMARY KEY, balance BIGINT NOT NULL CHECK (balance >= 0))`, b.t())); err != nil {
		return err
	}
	for id, bal := range balances {
		if _, err := b.pool.Exec(ctx, fmt.Sprintf(`INSERT INTO %s (id, balance) VALUES ($1, $2)`, b.t()), id, bal); err != nil {
			return err
		}
	}
	return nil
}

func (b *Bank) Transfer(ctx context.Context, from, to, amount int64) error {
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return err
	}
	«defer tx.Rollback(ctx)¦// ???»

	// Lock both rows, lowest id first, whatever the direction.
	rows, err := tx.Query(ctx, fmt.Sprintf(`SELECT id, balance FROM %s WHERE id = ANY($1) ORDER BY id «FOR UPDATE¦»`, b.t()), []int64{from, to})
	if err != nil {
		return err
	}
	bal := map[int64]int64{}
	for rows.Next() {
		var id, v int64
		if err := rows.Scan(&id, &v); err != nil {
			rows.Close()
			return err
		}
		bal[id] = v
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if bal[from] < amount {
		return ErrInsufficientFunds // the deferred Rollback cleans up
	}
	if _, err := tx.Exec(ctx, fmt.Sprintf(`UPDATE %s SET balance = balance - $1 WHERE id = $2`, b.t()), amount, from); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, fmt.Sprintf(`UPDATE %s SET balance = balance + $1 WHERE id = $2`, b.t()), amount, to); err != nil {
		return err
	}
	return «tx.Commit(ctx)¦nil»
}

func (b *Bank) Total(ctx context.Context) (int64, error) {
	var n int64
	err := b.pool.QueryRow(ctx, fmt.Sprintf(`SELECT COALESCE(SUM(balance), 0) FROM %s`, b.t())).Scan(&n)
	return n, err
}

func (b *Bank) Balance(ctx context.Context, id int64) (int64, error) {
	var n int64
	err := b.pool.QueryRow(ctx, fmt.Sprintf(`SELECT balance FROM %s WHERE id = $1`, b.t()), id).Scan(&n)
	return n, err
}
