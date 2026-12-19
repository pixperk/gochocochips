// Thundering herd: a hot cache key expires, and 1000 requests miss at the
// same moment and ALL hit the database. singleflight (from groupcache,
// now golang.org/x/sync/singleflight) makes concurrent callers for the
// same key share ONE call: the first does the work, the rest wait for its
// result.
//
//	v, err, shared := g.Do("user:42", func() (any, error) { return db.Load(42) })
//
// Implement the core: a map of in-flight calls, each with a WaitGroup that
// the waiters block on. The map is guarded by a mutex, but the slow call
// itself runs WITHOUT holding it (exercise 066 again!).
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type call struct {
	wg  sync.WaitGroup
	val string
	err error
	dups int
}

type Group struct {
	mu sync.Mutex
	m  map[string]*call
}

func (g *Group) Do(key string, fn func() (string, error)) (string, error, bool) {
	g.mu.Lock()
	if g.m == nil {
		g.m = map[string]*call{}
	}
	if c, ok := g.m[key]; ok {
		c.dups++
		g.mu.Unlock()
		«c.wg.Wait()¦// ???» // someone is already loading it: wait for them
		return c.val, c.err, true
	}
	c := &call{}
	c.wg.Add(1)
	g.m[key] = c
	«g.mu.Unlock()¦// ???»

	c.val, c.err = fn() // the slow part, no lock held
	c.wg.Done()

	g.mu.Lock()
	delete(g.m, key) // next caller after this starts a fresh load
	g.mu.Unlock()
	return c.val, c.err, c.dups > 0
}

func main() {
	var g Group
	var dbHits atomic.Int32
	load := func() (string, error) {
		dbHits.Add(1)
		time.Sleep(30 * time.Millisecond)
		return "profile of user 42", nil
	}

	var wg sync.WaitGroup
	var shared atomic.Int32
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err, sh := g.Do("user:42", load)
			if err != nil || v != "profile of user 42" {
				panic("wrong result")
			}
			if sh {
				shared.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Println("database hits:", dbHits.Load())
	fmt.Println("callers sharing a result:", shared.Load() == 100)

	g.Do("user:42", load) // a later call loads again: singleflight is not a cache
	fmt.Println("database hits:", dbHits.Load())
}
