// Deadlock by lock ordering. The oldest concurrency bug there is.
//
//	goroutine A: lock(x) ... lock(y)
//	goroutine B: lock(y) ... lock(x)
//
// A holds x and waits for y; B holds y and waits for x. Forever.
// Here: moving keys between two shards of a KV store. A move from shard 1
// to shard 2 and a move from shard 2 to shard 1 run at the same time.
// This program compiles and (almost always) dies with
// "fatal error: all goroutines are asleep - deadlock!".
//
// The fix used by databases and kernels: a GLOBAL lock order. Always lock
// the shard with the smaller ID first, whatever the direction of the move.
// Then a cycle in the waits-for graph is impossible.
package main

import (
	"fmt"
	"sync"
	"time"
)

type shard struct {
	id   int
	mu   sync.Mutex
	keys map[string]string
}

func move(from, to *shard, key string) {
«	first, second := from, to
	if second.id < first.id {
		first, second = second, first
	}
¦	first, second := from, to
»	first.mu.Lock()
	defer first.mu.Unlock()
	time.Sleep(time.Millisecond) // widen the window, like real work would
	second.mu.Lock()
	defer second.mu.Unlock()

	if v, ok := from.keys[key]; ok {
		delete(from.keys, key)
		to.keys[key] = v
	}
}

func main() {
	s1 := &shard{id: 1, keys: map[string]string{"a": "1", "b": "2"}}
	s2 := &shard{id: 2, keys: map[string]string{"x": "9", "y": "8"}}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); move(s1, s2, "a"); move(s1, s2, "b") }()
		go func() { defer wg.Done(); move(s2, s1, "a"); move(s2, s1, "x") }()
	}
	wg.Wait()
	fmt.Println("total keys still 4:", len(s1.keys)+len(s2.keys) == 4)
}
