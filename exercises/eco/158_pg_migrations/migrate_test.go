package migrate

import (
	"context"
	"fmt"
	"os"
	"slices"
	"sync"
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

func TestMigrate(t *testing.T) {
	ctx := context.Background()
	t.Run("applies all in order", func(t *testing.T) {
		pool, _ := testPool(t)
		got, err := Migrate(ctx, pool)
		want := []string{"001_create_kv.sql", "002_add_version.sql", "003_index_version.sql"}
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("Migrate = %v, %v; want %v", got, err, want)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO kv (key, value, version) VALUES ('a', '1', 2)`); err != nil {
			t.Fatalf("schema not in place after Migrate: %v (did you Commit?)", err)
		}
	})
	t.Run("idempotent", func(t *testing.T) {
		pool, _ := testPool(t)
		Migrate(ctx, pool)
		got, err := Migrate(ctx, pool)
		if err != nil || len(got) != 0 {
			t.Fatalf("second Migrate = %v, %v; want nothing applied", got, err)
		}
	})
	t.Run("concurrent instances", func(t *testing.T) {
		pool, _ := testPool(t)
		var wg sync.WaitGroup
		var mu sync.Mutex
		total := 0
		errs := 0
		for range 5 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got, err := Migrate(ctx, pool)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					errs++
				}
				total += len(got)
			}()
		}
		wg.Wait()
		if errs != 0 || total != 3 {
			t.Fatalf("5 concurrent migrators: %d errors, %d migrations applied in total; want 0 and 3 (lock?)", errs, total)
		}
	})
}
