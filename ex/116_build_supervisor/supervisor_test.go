package supervisor

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var fast = Policy{Initial: time.Millisecond, Max: 4 * time.Millisecond, MaxRestarts: 10}

func TestSupervisor(t *testing.T) {
	t.Run("success returns nil", func(t *testing.T) {
		calls := 0
		err := Run(context.Background(), func(context.Context) error { calls++; return nil }, fast, nil)
		if err != nil || calls != 1 {
			t.Fatalf("err=%v calls=%d, want nil and 1", err, calls)
		}
	})
	t.Run("restarts until success", func(t *testing.T) {
		calls := 0
		err := Run(context.Background(), func(context.Context) error {
			calls++
			if calls < 4 {
				return errors.New("crash")
			}
			return nil
		}, fast, nil)
		if err != nil || calls != 4 {
			t.Fatalf("err=%v calls=%d, want nil and 4", err, calls)
		}
	})
	t.Run("backoff doubles and caps", func(t *testing.T) {
		var delays []time.Duration
		var restarts []int
		calls := 0
		Run(context.Background(), func(context.Context) error {
			calls++
			if calls <= 5 {
				return errors.New("crash")
			}
			return nil
		}, fast, func(e Event) { delays = append(delays, e.Delay); restarts = append(restarts, e.Restart) })
		want := []time.Duration{1, 2, 4, 4, 4}
		if len(delays) != len(want) {
			t.Fatalf("got %d events, want %d", len(delays), len(want))
		}
		for i := range want {
			if delays[i] != want[i]*time.Millisecond || restarts[i] != i+1 {
				t.Fatalf("event %d: delay=%v restart=%d, want %v and %d", i, delays[i], restarts[i], want[i]*time.Millisecond, i+1)
			}
		}
	})
	t.Run("gives up after MaxRestarts", func(t *testing.T) {
		boom := errors.New("disk full")
		var calls atomic.Int32
		err := Run(context.Background(), func(context.Context) error { calls.Add(1); return boom },
			Policy{Initial: time.Millisecond, Max: time.Millisecond, MaxRestarts: 3}, nil)
		if !errors.Is(err, ErrTooManyRestarts) || !errors.Is(err, boom) {
			t.Fatalf("err = %v, want it to wrap ErrTooManyRestarts and the last error", err)
		}
		if calls.Load() != 4 {
			t.Fatalf("calls = %d, want 4 (first run + 3 restarts)", calls.Load())
		}
	})
	t.Run("recovers panics", func(t *testing.T) {
		calls := 0
		var got error
		err := Run(context.Background(), func(context.Context) error {
			calls++
			if calls == 1 {
				panic("nil map write")
			}
			return nil
		}, fast, func(e Event) { got = e.Err })
		if err != nil || got == nil || !strings.HasPrefix(got.Error(), "panic: ") {
			t.Fatalf("err=%v event err=%v; panics must become errors starting with \"panic: \"", err, got)
		}
	})
	t.Run("cancel during backoff", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		go func() { time.Sleep(20 * time.Millisecond); cancel() }()
		start := time.Now()
		err := Run(ctx, func(context.Context) error { return errors.New("crash") },
			Policy{Initial: time.Hour, Max: time.Hour, MaxRestarts: 5}, nil)
		if !errors.Is(err, context.Canceled) || time.Since(start) > time.Second {
			t.Fatalf("err=%v after %v; must return ctx.Err() promptly", err, time.Since(start))
		}
	})
	t.Run("cancel while running is not restarted", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		var calls atomic.Int32
		go func() { time.Sleep(10 * time.Millisecond); cancel() }()
		err := Run(ctx, func(ctx context.Context) error {
			calls.Add(1)
			<-ctx.Done()
			return ctx.Err()
		}, fast, nil)
		if !errors.Is(err, context.Canceled) || calls.Load() != 1 {
			t.Fatalf("err=%v calls=%d; a canceled service must not be restarted", err, calls.Load())
		}
	})
	t.Run("zero restarts", func(t *testing.T) {
		err := Run(context.Background(), func(context.Context) error { return errors.New("x") }, Policy{}, nil)
		if !errors.Is(err, ErrTooManyRestarts) {
			t.Fatalf("MaxRestarts 0 means never restart; got %v", err)
		}
	})
}
