// sync/atomic gives lock-free operations on single values:
//
//	var n atomic.Int64
//	n.Add(1); n.Load(); n.Store(5)
//	n.CompareAndSwap(old, new)   // set to new only if it is still old
//
// CompareAndSwap (CAS) in a loop is how you build "update if better":
// read the current value, decide, try to swap, retry if someone else won.
//
// In Raft the current term only ever goes UP. When many goroutines handle
// RPCs carrying terms, we keep the max seen term with a CAS loop.
// (Real Raft code usually holds a mutex for the whole state, but metrics,
// counters and flags like this are classic atomic territory.)
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type termTracker struct {
	term     atomic.Uint64
	bumps    atomic.Int64
}

// observe raises the term to t if t is higher. Returns true if it changed.
func (tt *termTracker) observe(t uint64) bool {
	for {
		cur := tt.term.«Load()¦???»
		if t <= cur {
			return false
		}
		if tt.term.CompareAndSwap(cur, «t¦???») {
			tt.bumps.Add(1)
			return true
		}
		// Someone else changed it in between. Loop and re-check.
	}
}

func main() {
	var tt termTracker
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := uint64(1); i <= 1000; i++ {
				tt.observe(i)
			}
		}()
	}
	wg.Wait()
	fmt.Println("final term:", tt.term.Load())
	fmt.Println("bumps between 1 and 8000:", tt.bumps.Load() >= 1 && tt.bumps.Load() <= 8000)
	fmt.Println("lower term ignored:", !tt.observe(5))

	var flag atomic.Bool
	flag.Store(true)
	fmt.Println(flag.Load())
}
