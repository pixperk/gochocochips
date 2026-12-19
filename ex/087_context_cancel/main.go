// context.Context carries cancellation (and deadlines, and a few values)
// across API boundaries and goroutines. It is the standard version of the
// done channel you built in chapter 09.
//
//	ctx, cancel := context.WithCancel(parent)
//	defer cancel()                  // ALWAYS, or the context leaks
//	select {
//	case <-ctx.Done():              // closed when canceled
//	    return ctx.Err()            // context.Canceled
//	case v := <-work:
//	}
//
// Contexts form a TREE: canceling a parent cancels every child, never the
// other way round. A Kubernetes controller manager cancels one root
// context on SIGTERM and every informer, worker and HTTP call stops.
//
// Convention: ctx is the FIRST parameter of a function, named ctx.
package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

func worker(«ctx context.Context¦???», name string, out chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case «<-ctx.Done()¦???»:
			out <- fmt.Sprintf("%s stopped: %v", name, ctx.Err())
			return
		case <-time.After(time.Millisecond):
			// pretend to work
		}
	}
}

func main() {
	root, cancelRoot := context.WithCancel(context.Background())
	defer cancelRoot()

	informers, cancelInformers := context.WithCancel(root)
	defer cancelInformers()

	out := make(chan string, 3)
	var wg sync.WaitGroup
	wg.Add(3)
	go worker(informers, "pod-informer", out, &wg)
	go worker(informers, "node-informer", out, &wg)
	go worker(root, "leader-election", out, &wg)

	time.Sleep(10 * time.Millisecond)
	cancelInformers() // only the informer subtree stops
	time.Sleep(10 * time.Millisecond)
	fmt.Println("leader election still running:", root.Err() == nil)

	«cancelRoot()¦// ???» // now everything stops
	wg.Wait()
	close(out)
	var lines []string
	for l := range out {
		lines = append(lines, l)
	}
	slices.Sort(lines)
	for _, l := range lines {
		fmt.Println(l)
	}
	fmt.Println(errors.Is(informers.Err(), context.Canceled))
}
