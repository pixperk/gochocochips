// Pattern: the GENERATOR. From Rob Pike's talk "Go Concurrency Patterns"
// (Google I/O 2012): a function that starts a goroutine and returns a
// receive-only channel. The channel is a handle on a running service.
//
//	func boring(msg string) <-chan string {
//	    c := make(chan string)
//	    go func() { for i := 0; ; i++ { c <- fmt.Sprintf("%s %d", msg, i) } }()
//	    return c
//	}
//
// Ours generates monotonically increasing Raft log indexes and stops
// after n values, closing the channel so callers can range over it.
package main

import "fmt"

func indexes(start, n int) <-chan int {
	c := make(chan int)
	«go func() {¦??? func() {»
		defer close(c)
		for i := 0; i < n; i++ {
			c <- start + i
		}
	}()
	return «c¦???»
}

func main() {
	for idx := range indexes(100, 4) {
		fmt.Print(idx, " ")
	}
	fmt.Println()

	// Two generators, read in lockstep.
	a, b := indexes(1, 3), indexes(10, 3)
	for range 3 {
		fmt.Println(<-a, <-b)
	}
}
