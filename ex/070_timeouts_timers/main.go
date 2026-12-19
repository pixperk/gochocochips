// Timeouts are just another channel in a select:
//
//	select {
//	case res := <-resultCh:
//	case <-time.After(200 * time.Millisecond):   // a channel that fires once
//	    return errTimeout
//	}
//
// In a LOOP, prefer one reusable time.Timer over time.After on every
// iteration (each After allocates a timer that lives until it fires):
//
//	t := time.NewTimer(d)
//	defer t.Stop()
//	...
//	t.Reset(d)   // since Go 1.23, Reset/Stop never leave a stale tick behind
//
// One more trap: if the worker goroutine sends on an UNBUFFERED channel
// after we already timed out, nobody receives and it is stuck forever.
// A buffer of 1 lets it finish and be garbage collected.
package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrTimeout = errors.New("request timed out")

func callWithTimeout(work time.Duration, limit time.Duration) (string, error) {
	res := make(chan string, «1¦???») // so a late worker never blocks forever
	go func() {
		time.Sleep(work)
		res <- fmt.Sprintf("done in %v", work)
	}()
	select {
	case r := <-res:
		return r, nil
	case <-«time.After(limit)¦???»:
		return "", ErrTimeout
	}
}

func main() {
	fmt.Println(callWithTimeout(5*time.Millisecond, 100*time.Millisecond))
	fmt.Println(callWithTimeout(200*time.Millisecond, 30*time.Millisecond))

	// A reusable timer measuring idle gaps between events.
	events := make(chan string)
	go func() {
		for _, gap := range []time.Duration{10, 10, 120, 10} {
			time.Sleep(gap * time.Millisecond)
			events <- fmt.Sprintf("event after %dms", gap)
		}
		close(events)
	}()
	idle := time.NewTimer(60 * time.Millisecond)
	defer idle.Stop()
	for {
		select {
		case e, ok := <-events:
			if !ok {
				fmt.Println("stream closed")
				return
			}
			fmt.Println(e)
			«idle.Reset(60 * time.Millisecond)¦???»
		case <-idle.C:
			fmt.Println("idle for 60ms!")
			idle.Reset(time.Hour) // do not fire again until the next event resets it
		}
	}
}
