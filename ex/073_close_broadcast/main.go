// Sending a value wakes ONE receiver. Closing a channel wakes ALL of them,
// at once, forever (every future receive returns immediately).
// That makes `close(done)` the standard broadcast "stop!" signal.
// Dave Cheney's "Curious Channels" calls a closed channel "never blocks".
//
// A chan struct{} carries no data, only the event. Kubernetes passes a
// stopCh <-chan struct{} into every controller for exactly this.
// (context.Context, chapter 10, builds on the same idea.)
package main

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

func worker(id int, stopCh «<-chan struct{}¦???», reports chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	processed := 0
	for {
		select {
		case <-stopCh:
			reports <- fmt.Sprintf("worker %d stopping", id)
			return
		default:
			processed++
			time.Sleep(time.Millisecond)
		}
	}
}

func main() {
	stopCh := make(chan struct{})
	reports := make(chan string, 4)
	var wg sync.WaitGroup
	for id := 1; id <= 4; id++ {
		wg.Add(1)
		go worker(id, stopCh, reports, &wg)
	}
	time.Sleep(20 * time.Millisecond)
	«close(stopCh)¦stopCh <- struct{}{}» // tell EVERY worker to stop
	wg.Wait()
	close(reports)

	var lines []string
	for r := range reports {
		lines = append(lines, r)
	}
	slices.Sort(lines)
	for _, l := range lines {
		fmt.Println(l)
	}
}
