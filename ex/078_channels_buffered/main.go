// A BUFFERED channel has room for N values:
//
//	ch := make(chan int, 3)
//	ch <- 1; ch <- 2; ch <- 3    // none of these block
//	ch <- 4                      // blocks until someone receives
//	len(ch), cap(ch)             // queued items, capacity
//
// Buffers absorb bursts; they do not make a slow consumer fast.
// A nice trick: a buffered channel of empty structs is a counting
// SEMAPHORE. Acquire = send, release = receive, capacity = max holders.
//
// Here only 2 snapshot uploads may run at once, to protect the disk.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	queue := make(chan string, 3)
	queue <- "e1"
	queue <- "e2"
	fmt.Println(len(queue), cap(queue))
	fmt.Println(<-queue, len(queue))

	sem := make(chan struct{}, «2¦???»)
	var running, peak atomic.Int32
	var wg sync.WaitGroup
	for i := 1; i <= 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			«sem <- struct{}{}¦???» // acquire a slot
			defer func() { «<-sem¦???» }() // release it
			n := running.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond) // "upload"
			running.Add(-1)
		}()
	}
	wg.Wait()
	fmt.Println("max concurrent uploads:", peak.Load())
}
