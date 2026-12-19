// [raft] Step 15: the propose path, etcd style.
//
// etcd's raft.Node runs ONE goroutine that owns all Raft state. The rest
// of the world talks to it through channels:
//
//	func (n *node) Propose(ctx context.Context, data []byte) error {
//	    select {
//	    case n.propc <- msg:      // handed to the raft goroutine
//	        return nil
//	    case <-ctx.Done():        // caller gave up
//	        return ctx.Err()
//	    case <-n.done:            // node stopped
//	        return ErrStopped
//	    }
//	}
//
// Combine that with the wait registry from exercise 098 and the client
// gets the applied result back. Single-owner state means no mutex around
// the log at all.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrStopped = errors.New("raft: stopped")

type proposal struct {
	id  int
	cmd string
}

type Node struct {
	propc  chan proposal
	done   chan struct{}
	waitMu sync.Mutex
	waits  map[int]chan string
	nextID int
	log    []string // owned by run(), nobody else touches it
}

func NewNode() *Node {
	n := &Node{propc: make(chan proposal), done: make(chan struct{}), waits: map[int]chan string{}}
	go n.run()
	return n
}

func (n *Node) run() {
	for {
		select {
		case p := <-n.propc:
			n.log = append(n.log, p.cmd)
			// pretend it got committed and applied right away
			n.trigger(p.id, fmt.Sprintf("index %d: %s", len(n.log), p.cmd))
		case <-n.done:
			return
		}
	}
}

func (n *Node) trigger(id int, res string) {
	n.waitMu.Lock()
	ch := n.waits[id]
	delete(n.waits, id)
	n.waitMu.Unlock()
	if ch != nil {
		ch <- res
	}
}

func (n *Node) Propose(ctx context.Context, cmd string) (string, error) {
	n.waitMu.Lock()
	n.nextID++
	id := n.nextID
	ch := make(chan string, 1)
	n.waits[id] = ch
	n.waitMu.Unlock()

	select {
	case n.propc <- proposal{id, cmd}:
	case «<-ctx.Done()¦???»:
		return "", ctx.Err()
	case <-n.done:
		return "", «ErrStopped¦???»
	}
	select {
	case res := <-ch:
		return res, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (n *Node) Stop() { close(n.done) }

func main() {
	n := NewNode()
	ctx := context.Background()
	var wg sync.WaitGroup
	results := make([]string, 3)
	for i, cmd := range []string{"set a 1", "set b 2", "set c 3"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := n.Propose(ctx, cmd)
			if err != nil {
				panic(err)
			}
			results[i] = res[len("index 1: "):] // index order depends on scheduling
		}()
	}
	wg.Wait()
	fmt.Println(results)

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err := n.Propose(canceled, "set d 4")
	fmt.Println(errors.Is(err, context.Canceled) || err == nil)

	n.Stop()
	_, err = n.Propose(ctx, "set e 5")
	fmt.Println(err)
}
