package bulk

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func testPool(t *testing.T) (*pgxpool.Pool, string) {
	t.Helper()
	url := os.Getenv("CHOCO_PG_URL")
	if url == "" {
		url = "postgres://choco:choco@localhost:5432/choco?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v (docker compose up -d postgres)", err)
	}
	schema := fmt.Sprintf("t_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v (docker compose up -d postgres)", err)
	}
	cfg, _ := pgxpool.ParseConfig(url)
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})
	return pool, schema
}

func pairs(n int, prefix string) [][2]string {
	out := make([][2]string, n)
	for i := range out {
		out[i] = [2]string{fmt.Sprintf("%s%05d", prefix, i), "v"}
	}
	return out
}

func TestBulk(t *testing.T) {
	ctx := context.Background()
	pool, _ := testPool(t)
	if _, err := pool.Exec(ctx, `CREATE TABLE kv (key TEXT PRIMARY KEY, value TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	count := func() int64 {
		var n int64
		pool.QueryRow(ctx, `SELECT count(*) FROM kv`).Scan(&n)
		return n
	}
	t.Run("batch", func(t *testing.T) {
		n, err := InsertBatch(ctx, pool, "kv", pairs(500, "b"))
		if err != nil || n != 500 || count() != 500 {
			t.Fatalf("InsertBatch = %d, %v; table has %d", n, err, count())
		}
	})
	t.Run("copy", func(t *testing.T) {
		n, err := CopyIn(ctx, pool, "kv", pairs(5000, "c"))
		if err != nil || n != 5000 || count() != 5500 {
			t.Fatalf("CopyIn = %d, %v; table has %d", n, err, count())
		}
	})
	t.Run("batch error stops", func(t *testing.T) {
		_, err := InsertBatch(ctx, pool, "kv", [][2]string{{"dup-1", "x"}, {"b00001", "dup"}})
		if err == nil {
			t.Fatal("a duplicate key in the batch must return an error")
		}
	})
}
