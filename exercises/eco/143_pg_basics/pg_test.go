package pg

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func pgURL() string {
	if u := os.Getenv("CHOCO_PG_URL"); u != "" {
		return u
	}
	return "postgres://choco:choco@localhost:5432/choco?sslmode=disable"
}

func newStore(t *testing.T) *Store {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, pgURL())
	if err != nil {
		t.Fatalf("connect: %v (is postgres running? docker compose up -d postgres)", err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping: %v (is postgres running? docker compose up -d postgres)", err)
	}
	s := &Store{pool: pool, table: fmt.Sprintf("users_%d", time.Now().UnixNano())}
	if err := s.CreateTable(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(context.Background(), "DROP TABLE IF EXISTS "+s.table) })
	return s
}

func TestUsers(t *testing.T) {
	ctx := context.Background()
	t.Run("insert and find", func(t *testing.T) {
		s := newStore(t)
		id, err := s.Insert(ctx, "aswi@example.com", "Aswi")
		if err != nil || id <= 0 {
			t.Fatalf("Insert: %d %v", id, err)
		}
		u, err := s.ByEmail(ctx, "aswi@example.com")
		if err != nil || u.Name != "Aswi" || u.ID != id {
			t.Fatalf("ByEmail: %+v %v", u, err)
		}
	})
	t.Run("not found", func(t *testing.T) {
		s := newStore(t)
		if _, err := s.ByEmail(ctx, "nobody@example.com"); !errors.Is(err, ErrNotFound) {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
	})
	t.Run("injection is just data", func(t *testing.T) {
		s := newStore(t)
		evil := "x'); DROP TABLE " + s.table + "; --"
		if _, err := s.Insert(ctx, "evil@example.com", evil); err != nil {
			t.Fatalf("Insert with quotes failed: %v (still building SQL by hand?)", err)
		}
		u, err := s.ByEmail(ctx, "evil@example.com")
		if err != nil || u.Name != evil {
			t.Fatalf("got %+v %v; the name must be stored literally", u, err)
		}
		if _, err := s.Insert(ctx, "o'brien@example.com", "Conan O'Brien"); err != nil {
			t.Fatalf("an apostrophe in a name broke the query: %v", err)
		}
	})
	t.Run("list", func(t *testing.T) {
		s := newStore(t)
		for _, n := range []string{"a", "b", "c"} {
			s.Insert(ctx, n+"@example.com", n)
		}
		all, err := s.All(ctx)
		if err != nil || len(all) != 3 || all[0].Name != "a" || all[2].Email != "c@example.com" {
			t.Fatalf("All: %+v %v", all, err)
		}
	})
}
