// [raft] Step 9: the applier, with sync.Cond.
//
// Once entries are committed, a background goroutine applies them to the
// state machine in order. It should SLEEP while there is nothing to do,
// and wake up the moment commitIndex moves. That is what sync.Cond is for:
//
//	cond := sync.NewCond(&mu)
//	mu.Lock()
//	for !condition {      // ALWAYS a loop: re-check after waking
//	    cond.Wait()       // atomically unlocks mu, sleeps, re-locks on wake
//	}
//	... condition holds, mu is held ...
//	mu.Unlock()
//
// Whoever changes the condition calls cond.Broadcast() (or Signal for one).
// This exact applier shape appears in countless MIT 6.5840 Raft solutions.
// (Many Go programmers prefer channels; chapter 08 shows that style.)
package main

import (
	"fmt"
	"sync"
	"time"
)

type Raft struct {
	mu          sync.Mutex
	cond        *sync.Cond
	log         []string // index 0 is a dummy
	commitIndex int
	lastApplied int
	applied     []string // what the state machine received, in order
	dead        bool
}

func NewRaft(log []string) *Raft {
	r := &Raft{log: log}
	r.cond = sync.NewCond(&r.mu)
	return r
}

func (r *Raft) applier(wg *sync.WaitGroup) {
	defer wg.Done()
	r.mu.Lock()
	defer r.mu.Unlock()
	for {
		for !r.dead && r.lastApplied >= r.commitIndex {
			«r.cond.Wait()¦???»
		}
		if r.lastApplied >= r.commitIndex { // dead and nothing left
			return
		}
		r.lastApplied++
		r.applied = append(r.applied, fmt.Sprintf("%d:%s", r.lastApplied, r.log[r.lastApplied]))
	}
}

// advance is called by the leader logic when a quorum acknowledges.
func (r *Raft) advance(commit int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if commit > r.commitIndex {
		r.commitIndex = commit
		«r.cond.Broadcast()¦???»
	}
}

func (r *Raft) kill() {
	r.mu.Lock()
	r.dead = true
	r.mu.Unlock()
	r.cond.Broadcast()
}

func main() {
	r := NewRaft([]string{"", "set a 1", "set b 2", "incr a", "del b", "set c 3"})
	var wg sync.WaitGroup
	wg.Add(1)
	go r.applier(&wg)

	r.advance(2)
	time.Sleep(10 * time.Millisecond)
	r.advance(1) // stale, ignored
	r.advance(5)
	time.Sleep(10 * time.Millisecond)
	r.kill()
	wg.Wait()
	fmt.Println(r.applied)
	fmt.Println("lastApplied:", r.lastApplied)
}
