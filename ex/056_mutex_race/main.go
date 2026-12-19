// A DATA RACE: two goroutines touch the same memory, at least one writes,
// and nothing orders them. `counter++` is really load, add, store; two
// goroutines interleave and increments vanish. Worse, the Go memory model
// says a racy program can behave arbitrarily.
//
// Tools: run with -race (the race detector) during tests, always.
// choco runs this exercise with -race if your machine supports it.
//
// Fix: protect the shared state with a sync.Mutex. Lock, touch, Unlock,
// and keep the critical section small. `defer mu.Unlock()` right after
// Lock() makes it impossible to forget.
//
// Here 50 goroutines count bytes received by a fake raft transport.
package main

import (
	"fmt"
	"sync"
)

type stats struct {
	«mu       sync.Mutex¦// ???»
	bytes    int
	messages int
}

func (s *stats) record(n int) {
	«s.mu.Lock()¦// ???»
	«defer s.mu.Unlock()¦// ???»
	s.bytes += n
	s.messages++
}

func (s *stats) snapshot() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bytes, s.messages
}

func main() {
	var s stats
	var wg sync.WaitGroup
	for g := 0; g < 50; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 2000; i++ {
				s.record(3)
			}
		}()
	}
	wg.Wait()
	b, m := s.snapshot()
	fmt.Println("bytes:", b, "messages:", m)
}
