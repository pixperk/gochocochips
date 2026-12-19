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

func newQueue(t *testing.T) *Queue {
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
	q := &Queue{pool: pool, table: fmt.Sprintf("jobs_%d", time.Now().UnixNano())}
	if err := q.Setup(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(context.Background(), "DROP TABLE IF EXISTS "+q.table) })
	return q
}

func TestQueue(t *testing.T) {
	ctx := context.Background()
	t.Run("fifo", func(t *testing.T) {
		q := newQueue(t)
		q.Enqueue(ctx, "first")
		q.Enqueue(ctx, "second")
		_, p, err := q.Dequeue(ctx, "w1")
		if err != nil || p != "first" {
			t.Fatalf("got %q %v", p, err)
		}
	})
	t.Run("empty", func(t *testing.T) {
		q := newQueue(t)
		if _, _, err := q.Dequeue(ctx, "w1"); !errors.Is(err, ErrEmpty) {
			t.Fatalf("err = %v, want ErrEmpty", err)
		}
	})
	t.Run("claimed jobs are not handed out twice", func(t *testing.T) {
		q := newQueue(t)
		q.Enqueue(ctx, "only")
		q.Dequeue(ctx, "w1")
		if _, _, err := q.Dequeue(ctx, "w2"); !errors.Is(err, ErrEmpty) {
			t.Fatalf("second Dequeue got a running job: %v", err)
		}
	})
	t.Run("concurrent workers, each job exactly once", func(t *testing.T) {
		q := newQueue(t)
		for i := range 100 {
			q.Enqueue(ctx, fmt.Sprint("job-", i))
		}
		var mu sync.Mutex
		seen := map[int64]string{}
		var wg sync.WaitGroup
		for w := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				name := fmt.Sprint("worker-", w)
				for {
					id, _, err := q.Dequeue(ctx, name)
					if errors.Is(err, ErrEmpty) {
						return
					}
					if err != nil {
						t.Error(err)
						return
					}
					mu.Lock()
					if prev, dup := seen[id]; dup {
						t.Errorf("job %d processed by %s and %s", id, prev, name)
					}
					seen[id] = name
					mu.Unlock()
					q.Complete(ctx, id)
				}
			}()
		}
		wg.Wait()
		if len(seen) != 100 {
			t.Fatalf("processed %d jobs, want 100", len(seen))
		}
		if n, _ := q.Count(ctx, "done"); n != 100 {
			t.Fatalf("done = %d", n)
		}
	})
}
