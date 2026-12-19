// [raft] Step 14: RPCs with deadlines, and a clean shutdown.
//
// Two places where Raft needs context:
//
//  1. Every RPC gets its own short deadline. A heartbeat that takes longer
//     than the election timeout is worthless; waiting for it just delays
//     noticing the peer is gone.
//  2. The node has a lifetime context. Stop() cancels it, and every
//     goroutine (tickers, replicators, appliers) exits. Tests in the
//     6.5840 labs create and kill hundreds of nodes; leaked goroutines
//     from killed nodes cause the weirdest bugs.
package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

type transport struct{ latency map[string]time.Duration }

// Call simulates sending an RPC to peer.
func (t *transport) Call(ctx context.Context, peer string) error {
	select {
	case <-time.After(t.latency[peer]):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type Node struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	t      *transport
	mu     sync.Mutex
	log    []string
}

func NewNode(t *transport) *Node {
	ctx, cancel := context.WithCancel(context.Background())
	return &Node{ctx: ctx, cancel: cancel, t: t}
}

func (n *Node) record(s string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.log = append(n.log, s)
}

// heartbeat sends one RPC with a 30ms per-call deadline derived from the node's context.
func (n *Node) heartbeat(peer string) {
	ctx, cancel := context.WithTimeout(«n.ctx¦context.Background()», 30*time.Millisecond)
	defer cancel()
	err := n.t.Call(ctx, peer)
	switch {
	case err == nil:
		n.record(peer + ": ok")
	case errors.Is(err, context.DeadlineExceeded):
		n.record(peer + ": timeout")
	default:
		n.record(peer + ": " + err.Error())
	}
}

func (n *Node) Start(peers []string) {
	for _, p := range peers {
		n.wg.Add(1)
		go func() {
			defer n.wg.Done()
			n.heartbeat(p)
		}()
	}
}

// Stop cancels everything and waits for all goroutines to exit.
func (n *Node) Stop() {
	«n.cancel()¦// ???»
	n.wg.Wait()
}

func main() {
	t := &transport{latency: map[string]time.Duration{"n2": 2 * time.Millisecond, "n3": 200 * time.Millisecond, "n4": 10 * time.Second}}
	n := NewNode(t)
	n.Start([]string{"n2", "n3"})
	time.Sleep(60 * time.Millisecond)
	n.Start([]string{"n4"})
	start := time.Now()
	time.Sleep(5 * time.Millisecond)
	n.Stop() // n4's call is still in flight; it must be canceled, not awaited
	slices.Sort(n.log)
	fmt.Println(n.log)
	fmt.Println("stopped quickly:", time.Since(start) < 200*time.Millisecond)
}
