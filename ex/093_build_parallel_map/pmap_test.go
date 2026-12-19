package pmap

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestParallelMap(t *testing.T) {
	t.Run("results in input order", func(t *testing.T) {
		in := []int{5, 1, 4, 2, 3}
		got, err := ParallelMap(context.Background(), in, 3, func(_ context.Context, n int) (string, error) {
			time.Sleep(time.Duration(n) * time.Millisecond) // finish out of order
			return fmt.Sprint(n * n), nil
		})
		if err != nil || !slices.Equal(got, []string{"25", "1", "16", "4", "9"}) {
			t.Fatalf("got %v, %v", got, err)
		}
	})
	t.Run("bounded concurrency", func(t *testing.T) {
		var cur, peak atomic.Int32
		_, err := ParallelMap(context.Background(), make([]int, 30), 4, func(_ context.Context, _ int) (int, error) {
			n := cur.Add(1)
			for p := peak.Load(); n > p && !peak.CompareAndSwap(p, n); p = peak.Load() {
			}
			time.Sleep(2 * time.Millisecond)
			cur.Add(-1)
			return 0, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if p := peak.Load(); p > 4 || p < 2 {
			t.Fatalf("peak concurrency %d, want between 2 and 4", p)
		}
	})
	t.Run("workers below one", func(t *testing.T) {
		got, err := ParallelMap(context.Background(), []int{1, 2}, 0, func(_ context.Context, n int) (int, error) { return n, nil })
		if err != nil || !slices.Equal(got, []int{1, 2}) {
			t.Fatalf("workers=0 should act like 1, got %v %v", got, err)
		}
	})
	t.Run("first error wins and cancels", func(t *testing.T) {
		boom := errors.New("boom")
		var started atomic.Int32
		start := time.Now()
		got, err := ParallelMap(context.Background(), make([]int, 100), 4, func(ctx context.Context, _ int) (int, error) {
			if started.Add(1) == 3 {
				return 0, boom
			}
			select {
			case <-time.After(300 * time.Millisecond):
				return 1, nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		})
		if !errors.Is(err, boom) || got != nil {
			t.Fatalf("got %v, %v; want nil, boom", got, err)
		}
		if time.Since(start) > 200*time.Millisecond {
			t.Fatal("other calls were not canceled after the error")
		}
		if n := started.Load(); n > 10 {
			t.Fatalf("started %d items after the failure, should stop early", n)
		}
	})
	t.Run("parent cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		var calls atomic.Int32
		go func() { time.Sleep(10 * time.Millisecond); cancel() }()
		_, err := ParallelMap(ctx, make([]int, 1000), 2, func(ctx context.Context, _ int) (int, error) {
			calls.Add(1)
			select {
			case <-time.After(5 * time.Millisecond):
				return 0, nil
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
		if calls.Load() > 50 {
			t.Fatalf("kept starting work after cancel: %d calls", calls.Load())
		}
	})
	t.Run("already canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := ParallelMap(ctx, []int{1, 2, 3}, 2, func(context.Context, int) (int, error) { return 0, nil })
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	})
	t.Run("empty input", func(t *testing.T) {
		got, err := ParallelMap(context.Background(), []int{}, 3, func(context.Context, int) (int, error) { return 0, nil })
		if err != nil || len(got) != 0 {
			t.Fatalf("got %v, %v", got, err)
		}
	})
	t.Run("no goroutine leaks", func(t *testing.T) {
		before := runtime.NumGoroutine()
		for range 20 {
			ParallelMap(context.Background(), make([]int, 10), 3, func(context.Context, int) (int, error) {
				return 0, errors.New("x")
			})
		}
		time.Sleep(20 * time.Millisecond)
		if after := runtime.NumGoroutine(); after > before+2 {
			t.Fatalf("goroutines before=%d after=%d, something is still running", before, after)
		}
	})
}
