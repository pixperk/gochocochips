// The Go memory model in one sentence: if goroutine B must see a write
// made by goroutine A, there must be a HAPPENS-BEFORE edge between them,
// created by a synchronisation operation: a channel send/receive, a
// mutex unlock/lock, an atomic store/load, WaitGroup.Done/Wait, Once...
//
// Without one, B may NEVER see the write, or see it torn, or see writes
// in a different order than A made them. The compiler is allowed to hoist
// `for !ready {}` into an infinite loop. "It works on my laptop" means
// nothing here.
//
//	data = "x"; ready = true      // A
//	for !ready {}; use(data)      // B: BROKEN, a data race on both variables
//
// Fix it twice: once with an atomic flag, once with a channel.
// (Russ Cox's "Hardware Memory Models" and "Programming Language Memory
// Models" posts explain why this is so hard to get right without rules.)
package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
)

var (
	config string
	ready  «atomic.Bool¦bool»
)

func publisher() {
	config = "leader=n3 term=7"
	ready.Store(true) // the atomic store "releases" config to whoever loads true
}

func main() {
	go publisher()
	for !ready.Load() {
		runtime.Gosched()
	}
	fmt.Println("saw:", config)

	// Version two: a channel close is a happens-before edge too.
	var snapshot []int
	done := make(chan struct{})
	go func() {
		snapshot = []int{3, 1, 4, 1, 5}
		«close(done)¦// ???»
	}()
	<-done
	fmt.Println("snapshot:", snapshot)
}
