// A goroutine is a function running concurrently, started with `go`.
// They are cheap (a few KB of stack), so a server may run 100k of them.
//
// main does not wait for goroutines. When main returns, the program ends,
// mid-sentence if necessary. sync.WaitGroup is how you wait:
//
//	var wg sync.WaitGroup
//	for ... {
//	    wg.Add(1)              // BEFORE starting the goroutine
//	    go func() {
//	        defer wg.Done()    // always, even on early return
//	        ...
//	    }()
//	}
//	wg.Wait()
//
// (Go 1.25 adds wg.Go(func) that does Add and Done for you.)
//
// Writing to DIFFERENT indexes of a slice from different goroutines is
// safe. Appending to the same slice is not. So: preallocate, write by index.
package main

import (
	"fmt"
	"sync"
	"time"
)

// probe pretends to check a replica's health over the network.
func probe(addr string) string {
	time.Sleep(time.Duration(len(addr)) * time.Millisecond)
	return addr + " healthy"
}

func main() {
	replicas := []string{"10.0.0.1:2379", "10.0.0.22:2379", "10.0.0.3:2379", "10.0.0.144:2379"}
	results := make([]string, len(replicas))

	var wg sync.WaitGroup
	start := time.Now()
	for i, addr := range replicas {
		«wg.Add(1)¦// ???»
		go func() {
			«defer wg.Done()¦// ???»
			results[i] = probe(addr) // since Go 1.22 each iteration has its own i and addr
		}()
	}
	«wg.Wait()¦// ???»

	for _, r := range results {
		fmt.Println(r)
	}
	fmt.Println("parallel:", time.Since(start) < 40*time.Millisecond)
}
