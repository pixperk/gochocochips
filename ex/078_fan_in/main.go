// Pattern: FAN-OUT, FAN-IN. Several goroutines read from the same channel
// (fan-out, spreads work). A merge function multiplexes their outputs onto
// one channel (fan-in). From the same Go blog post:
//
//	func merge(cs ...<-chan int) <-chan int {
//	    var wg sync.WaitGroup
//	    out := make(chan int)
//	    output := func(c <-chan int) { for n := range c { out <- n }; wg.Done() }
//	    wg.Add(len(cs))
//	    for _, c := range cs { go output(c) }
//	    go func() { wg.Wait(); close(out) }()   // close ONCE, after ALL senders
//	    return out
//	}
//
// We compute checksums of "WAL segments" with three workers.
package main

import (
	"fmt"
	"hash/crc32"
	"slices"
	"sync"
)

func source(segs ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, s := range segs {
			out <- s
		}
	}()
	return out
}

func checksum(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for s := range in {
			out <- fmt.Sprintf("%s:%08x", s, crc32.ChecksumIEEE([]byte(s)))
		}
	}()
	return out
}

func merge(cs ...<-chan string) <-chan string {
	var wg sync.WaitGroup
	out := make(chan string)
	«wg.Add(len(cs))¦// ???»
	for _, c := range cs {
		go func() {
			defer wg.Done()
			for v := range c {
				out <- v
			}
		}()
	}
	go func() {
		«wg.Wait()¦// ???»
		close(out)
	}()
	return out
}

func main() {
	in := source("wal-0001", "wal-0002", "wal-0003", "wal-0004", "wal-0005")
	// Fan out: three workers share the same input channel.
	c1, c2, c3 := checksum(in), checksum(in), checksum(in)
	var results []string
	for r := range merge(c1, c2, c3) {
		results = append(results, r)
	}
	slices.Sort(results)
	for _, r := range results {
		fmt.Println(r)
	}
}
