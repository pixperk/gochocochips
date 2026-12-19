package pg

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newBank(t *testing.T, balances map[int64]int64) *Bank {
	t.Helper()
	url := os.Getenv("CHOCO_PG_URL")
	if url == "" {
		url = "postgres://choco:choco@localhost:5432/choco?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v (docker compose up -d postgres)", err)
	}
	t.Cleanup(pool.Close)
	b := &Bank{pool: pool, table: fmt.Sprintf("accounts_%d", time.Now().UnixNano())}
	if err := b.Setup(ctx, balances); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(context.Background(), "DROP TABLE IF EXISTS "+b.table) })
	return b
}

func TestTransfers(t *testing.T) {
	ctx := context.Background()
	t.Run("transfer moves money", func(t *testing.T) {
		b := newBank(t, map[int64]int64{1: 100, 2: 0})
		if err := b.Transfer(ctx, 1, 2, 30); err != nil {
			t.Fatal(err)
		}
		a, _ := b.Balance(ctx, 1)
		c, _ := b.Balance(ctx, 2)
		if a != 70 || c != 30 {
			t.Fatalf("balances %d %d, want 70 30 (did you Commit?)", a, c)
		}
	})
	t.Run("insufficient funds changes nothing", func(t *testing.T) {
		b := newBank(t, map[int64]int64{1: 10, 2: 0})
		if err := b.Transfer(ctx, 1, 2, 50); !errors.Is(err, ErrInsufficientFunds) {
			t.Fatalf("err = %v", err)
		}
		if a, _ := b.Balance(ctx, 1); a != 10 {
			t.Fatalf("balance %d, want 10", a)
		}
	})
	t.Run("no connection leaks", func(t *testing.T) {
		b := newBank(t, map[int64]int64{1: 5, 2: 0})
		for range 30 {
			b.Transfer(ctx, 1, 2, 100) // always fails
		}
		if n := b.pool.Stat().AcquiredConns(); n != 0 {
			t.Fatalf("%d connections still checked out: transactions are left open (Rollback?)", n)
		}
	})
	t.Run("concurrent transfers keep the total", func(t *testing.T) {
		b := newBank(t, map[int64]int64{1: 1000, 2: 1000, 3: 1000})
		var wg sync.WaitGroup
		errs := make(chan error, 300)
		pairs := [][2]int64{{1, 2}, {2, 1}, {2, 3}, {3, 1}, {1, 3}, {3, 2}}
		for i := range 60 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				p := pairs[i%len(pairs)]
				if err := b.Transfer(ctx, p[0], p[1], 7); err != nil && !errors.Is(err, ErrInsufficientFunds) {
					errs <- err
				}
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatalf("transfer failed: %v (deadlock? lost update?)", err)
		}
		if total, _ := b.Total(ctx); total != 3000 {
			t.Fatalf("total = %d, want 3000: money appeared or vanished", total)
		}
	})
}
