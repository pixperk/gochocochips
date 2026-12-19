«package supervisor

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Service is a long-running task.
type Service func(ctx context.Context) error

// Policy controls restarts.
type Policy struct {
	Initial     time.Duration
	Max         time.Duration
	MaxRestarts int
}

// Event describes one restart.
type Event struct {
	Restart int
	Err     error
	Delay   time.Duration
}

// ErrTooManyRestarts is returned when the restart budget is spent.
var ErrTooManyRestarts = errors.New("too many restarts")

func attempt(ctx context.Context, svc Service) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return svc(ctx)
}

// Run supervises svc until it succeeds, the budget runs out, or ctx ends.
func Run(ctx context.Context, svc Service, p Policy, onEvent func(Event)) error {
	delay := p.Initial
	for restarts := 0; ; restarts++ {
		err := attempt(ctx, svc)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if restarts >= p.MaxRestarts {
			return fmt.Errorf("%w: %w", ErrTooManyRestarts, err)
		}
		if restarts > 0 {
			delay = min(delay*2, p.Max)
		}
		delay = min(delay, p.Max)
		if onEvent != nil {
			onEvent(Event{Restart: restarts + 1, Err: err, Delay: delay})
		}
		t := time.NewTimer(delay)
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		}
	}
}
¦package supervisor

// Read README.md, then build the supervisor here.
»
