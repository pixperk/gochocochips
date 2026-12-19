// A CIRCUIT BREAKER stops hammering a dependency that is already down.
// Three states (Michael Nygard, "Release It!"; sony/gobreaker; Envoy's
// outlier detection):
//
//	closed     calls go through, failures are counted
//	open       calls fail fast for a cooldown period
//	half-open  after the cooldown, ONE trial call is allowed;
//	           success closes the breaker, failure opens it again
//
// We inject the clock (now func() time.Time) so tests can move time
// without sleeping. That is how you test anything time based.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type State int

const (
	Closed State = iota
	Open
	HalfOpen
)

func (s State) String() string { return [...]string{"closed", "open", "half-open"}[s] }

var ErrOpen = errors.New("circuit open: failing fast")

type Breaker struct {
	mu        sync.Mutex
	state     State
	failures  int
	threshold int
	cooldown  time.Duration
	openedAt  time.Time
	now       func() time.Time
}

func (b *Breaker) Call(fn func() error) error {
	b.mu.Lock()
	if b.state == Open {
		if b.now().Sub(b.openedAt) < b.cooldown {
			b.mu.Unlock()
			return ErrOpen
		}
		b.state = «HalfOpen¦???» // cooldown over: allow a trial
	}
	b.mu.Unlock()

	err := fn()

	b.mu.Lock()
	defer b.mu.Unlock()
	if err != nil {
		b.failures++
		if b.state == HalfOpen || b.failures >= b.threshold {
			b.state, b.openedAt = Open, «b.now()¦???»
		}
		return err
	}
	b.state, b.failures = Closed, 0
	return nil
}

func main() {
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	b := &Breaker{threshold: 3, cooldown: 10 * time.Second, now: func() time.Time { return clock }}
	down := func() error { return errors.New("connection refused") }
	up := func() error { return nil }

	for i := 1; i <= 5; i++ {
		err := b.Call(down)
		fmt.Printf("call %d: %v (state %v)\n", i, err, b.state)
	}
	clock = clock.Add(11 * time.Second)
	fmt.Println("trial:", b.Call(down), "state", b.state)
	clock = clock.Add(5 * time.Second)
	fmt.Println("too soon:", b.Call(up), "state", b.state)
	clock = clock.Add(6 * time.Second)
	fmt.Println("trial:", b.Call(up), "state", b.state)
}
