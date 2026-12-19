// golang.org/x/sync/errgroup is the most useful concurrency package
// outside the standard library. A Group runs goroutines, waits for all of
// them, returns the FIRST error, and (WithContext) cancels the others.
// Kubernetes, Docker and Prometheus all use it.
//
//	g, ctx := errgroup.WithContext(ctx)
//	for _, url := range urls {
//	    g.Go(func() error { return fetch(ctx, url) })
//	}
//	if err := g.Wait(); err != nil { ... }
//
// You will use the real one in the ecosystem chapters. Here, build the
// core of it yourself with a WaitGroup, a sync.Once and a done channel.
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Group struct {
	wg      sync.WaitGroup
	errOnce sync.Once
	err     error
	done    chan struct{} // closed on the first error, a poor man's ctx.Done()
}

func NewGroup() *Group { return &Group{done: make(chan struct{})} }

func (g *Group) Go(f func(done <-chan struct{}) error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := f(g.done); err != nil {
			g.errOnce.«Do(func() {¦???(func() {»
				g.err = err
				close(g.done) // safe: Once guarantees a single close
			})
		}
	}()
}

func (g *Group) Wait() error {
	«g.wg.Wait()¦// ???»
	return g.err
}

func replicate(peer string, fail bool) func(<-chan struct{}) error {
	return func(done <-chan struct{}) error {
		if fail {
			time.Sleep(5 * time.Millisecond)
			return fmt.Errorf("replicate to %s: connection refused", peer)
		}
		select {
		case <-time.After(500 * time.Millisecond): // a slow, healthy peer
			return nil
		case <-done:
			return errors.New("canceled") // someone else failed, stop early
		}
	}
}

func main() {
	start := time.Now()
	g := NewGroup()
	g.Go(replicate("n2", false))
	g.Go(replicate("n3", true))
	g.Go(replicate("n4", false))
	err := g.Wait()
	fmt.Println("err:", err)
	fmt.Println("canceled the slow peers early:", time.Since(start) < 300*time.Millisecond)

	ok := NewGroup()
	ok.Go(func(<-chan struct{}) error { return nil })
	fmt.Println("all good:", ok.Wait())
}
