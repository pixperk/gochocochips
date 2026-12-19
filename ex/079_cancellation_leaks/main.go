// Pipelines leak goroutines when the consumer stops early. If main only
// wants the FIRST match, the upstream stages block forever on a send
// nobody receives. Each leak holds memory, and in a server they pile up.
//
// The fix from the Go blog: pass a `done` channel to every stage, and
// make every send a select that also watches done:
//
//	select {
//	case out <- v:
//	case <-done:
//	    return
//	}
//
// Then the consumer closes done when it loses interest, and everyone
// upstream returns. (Context, next chapter, is this idea standardised.)
package main

import (
	"fmt"
	"runtime"
	"time"
)

func numbers(done <-chan struct{}) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; ; i++ {
			select {
			case out <- i:
			case «<-done¦???»:
				return
			}
		}
	}()
	return out
}

func squares(done <-chan struct{}, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			«select {
			case out <- n * n:
			case <-done:
				return
			}¦out <- n * n // ??? this send can block forever»
		}
	}()
	return out
}

func main() {
	before := runtime.NumGoroutine()

	done := make(chan struct{})
	for sq := range squares(done, numbers(done)) {
		if sq > 50 {
			fmt.Println("first square over 50:", sq)
			break
		}
	}
	«close(done)¦// ???» // tell every stage we are not listening anymore

	time.Sleep(20 * time.Millisecond) // give the stages a moment to exit
	fmt.Println("leaked goroutines:", runtime.NumGoroutine()-before)
}
