// time.Ticker delivers a tick every interval until you Stop it.
// A Raft leader sends heartbeats (empty AppendEntries) on a ticker so
// followers know it is alive and do not start elections.
//
//	t := time.NewTicker(50 * time.Millisecond)
//	defer t.Stop()            // otherwise it keeps ticking (and costs CPU)
//	for {
//	    select {
//	    case <-t.C:   send heartbeat
//	    case <-stop:  return
//	    }
//	}
//
// Ticks are dropped (not queued) if you are too slow to receive them,
// so a ticker never builds an unbounded backlog. Nice property!
package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

func leader(interval time.Duration, stop <-chan struct{}, beats *atomic.Int32, done chan<- struct{}) {
	t := «time.NewTicker(interval)¦???»
	defer «t.Stop()¦???»
	defer close(done)
	for {
		select {
		case <-«t.C¦???»:
			beats.Add(1)
		case <-stop:
			return
		}
	}
}

func main() {
	var beats atomic.Int32
	stop := make(chan struct{})
	done := make(chan struct{})
	go leader(10*time.Millisecond, stop, &beats, done)

	time.Sleep(105 * time.Millisecond)
	close(stop)
	<-done
	n := beats.Load()
	fmt.Println("about 10 heartbeats:", n >= 7 && n <= 11)
	time.Sleep(30 * time.Millisecond)
	fmt.Println("stopped ticking:", beats.Load() == n)
}
