// [raft] Step 11: the election timer goroutine.
//
// A follower runs a loop like this:
//
//	heartbeat arrives   -> reset the election timer
//	timer fires         -> become candidate, start an election, reset timer
//	stop                -> exit cleanly
//
// One reusable time.Timer, one select. Remember from exercise 070 that
// since Go 1.23 timer.Reset is safe to call at any time.
//
// The timings below are generous so the output is reproducible:
// three heartbeats 20ms apart keep the 80ms timer from firing, then
// silence makes it fire once, then we stop before it fires again.
package main

import (
	"fmt"
	"time"
)

type follower struct {
	term       int
	heartbeats chan int // carries the leader's term
	stop       chan struct{}
	events     chan string
}

func (f *follower) run(timeout time.Duration) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	defer close(f.events)
	for {
		select {
		case term := <-f.heartbeats:
			if term >= f.term {
				f.term = term
				«timer.Reset(timeout)¦???»
				f.events <- fmt.Sprintf("heartbeat term %d: timer reset", term)
			}
		case «<-timer.C¦???»:
			f.term++
			f.events <- fmt.Sprintf("election timeout: candidate for term %d", f.term)
			timer.Reset(timeout)
		case <-f.stop:
			f.events <- "stopped"
			return
		}
	}
}

func main() {
	f := &follower{term: 1, heartbeats: make(chan int), stop: make(chan struct{}), events: make(chan string, 16)}
	go f.run(80 * time.Millisecond)

	for range 3 {
		time.Sleep(20 * time.Millisecond)
		f.heartbeats <- 1
	}
	f.heartbeats <- 0 // stale term: ignored, does NOT reset the timer
	time.Sleep(130 * time.Millisecond) // timer fires at ~80ms, next would be ~160ms
	close(f.stop)

	for e := range f.events {
		fmt.Println(e)
	}
}
