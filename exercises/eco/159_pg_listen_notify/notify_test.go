package notify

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

func TestListenNotify(t *testing.T) {
	url := os.Getenv("CHOCO_PG_URL")
	if url == "" {
		url = "postgres://choco:choco@localhost:5432/choco?sslmode=disable"
	}
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatalf("connect: %v (docker compose up -d postgres)", err)
	}
	defer pool.Close()
	channel := fmt.Sprintf("kv_changes_%d", time.Now().UnixNano())

	ctx, cancel := context.WithCancel(context.Background())
	var mu sync.Mutex
	var got []string
	ready := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- Listen(ctx, pool, channel, ready, func(p string) {
			mu.Lock()
			got = append(got, p)
			mu.Unlock()
		})
	}()
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("Listen never became ready")
	}
	for _, p := range []string{"a=1", "b=2", "a=3"} {
		if err := Publish(context.Background(), pool, channel, p); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n == 3 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	cancel()
	err = <-done
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 3 || got[0] != "a=1" || got[2] != "a=3" {
		t.Fatalf("received %v, want [a=1 b=2 a=3]", got)
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Listen returned %v after cancel, want context.Canceled", err)
	}
}
