// Pattern: BOUNDED PARALLELISM. Starting one goroutine per item is fine for
// 10 items and a disaster for 10 million files (open file limits, memory).
// The Go blog's MD5 example starts a FIXED number of digesters that all
// read from one channel of paths.
//
//	paths  -> [digester x N] -> results
//
// Same shape as `docker pull` downloading at most 3 layers at a time
// (--max-concurrent-downloads), or a vLLM-style server capping requests in
// flight. Here we hash 12 "files" with exactly 3 workers.
package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
)

type result struct {
	path string
	sum  [32]byte
}

func digest(paths <-chan string, results chan<- result, inFlight, peak *atomic.Int32) {
	for p := range paths {
		n := inFlight.Add(1)
		for old := peak.Load(); n > old && !peak.CompareAndSwap(old, n); old = peak.Load() {
		}
		results <- result{p, sha256.Sum256([]byte("contents of " + p))}
		inFlight.Add(-1)
	}
}

func main() {
	const workers = 3
	paths := make(chan string)
	results := make(chan result)
	var inFlight, peak atomic.Int32

	go func() {
		defer close(paths)
		for i := 1; i <= 12; i++ {
			paths <- fmt.Sprintf("layer-%02d.tar", i)
		}
	}()

	var wg sync.WaitGroup
	for range «workers¦???» {
		wg.Add(1)
		go func() {
			defer wg.Done()
			digest(paths, results, &inFlight, &peak)
		}()
	}
	go func() {
		wg.Wait()
		«close(results)¦// ???»
	}()

	var out []string
	for r := range results {
		out = append(out, fmt.Sprintf("%s %x", r.path, r.sum[:4]))
	}
	slices.Sort(out)
	for _, l := range out {
		fmt.Println(l)
	}
	fmt.Println("never more than", workers, "at once:", peak.Load() <= workers)
}
