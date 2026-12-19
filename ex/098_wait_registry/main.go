// How does `etcdctl put a 1` get its answer back? The request becomes a
// Raft proposal with a unique ID. The server REGISTERS that ID and waits.
// Much later, the apply loop applies the committed entry and TRIGGERS the
// ID with the result. etcd's pkg/wait is tiny:
//
//	type Wait interface {
//	    Register(id uint64) <-chan any
//	    Trigger(id uint64, x any)
//	    IsRegistered(id uint64) bool
//	}
//
// The returned channel is buffered (size 1) so Trigger never blocks, even
// if the requester already gave up (timeout) and is not listening.
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Wait struct {
	mu sync.Mutex
	m  map[uint64]chan any
}

func NewWait() *Wait { return &Wait{m: map[uint64]chan any{}} }

func (w *Wait) Register(id uint64) <-chan any {
	w.mu.Lock()
	defer w.mu.Unlock()
	ch := make(chan any, «1¦???»)
	if _, dup := w.m[id]; dup {
		panic(fmt.Sprintf("dup id %d", id))
	}
	w.m[id] = ch
	return ch
}

func (w *Wait) Trigger(id uint64, x any) {
	w.mu.Lock()
	ch := w.m[id]
	«delete(w.m, id)¦// ???»
	w.mu.Unlock()
	if ch != nil {
		ch <- x
		close(ch)
	}
}

func (w *Wait) IsRegistered(id uint64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, ok := w.m[id]
	return ok
}

// put is the request path: register, propose, wait for apply or timeout.
func put(ctx context.Context, w *Wait, propc chan<- uint64, id uint64) (any, error) {
	ch := w.Register(id)
	propc <- id
	select {
	case res := <-ch:
		return res, nil
	case <-ctx.Done():
		w.Trigger(id, nil) // clean up our registration
		return nil, ctx.Err()
	}
}

func main() {
	w := NewWait()
	propc := make(chan uint64, 10)
	// The apply loop: commits proposals after a delay. Proposal 3 is "lost"
	// (the leader crashed before replicating it).
	go func() {
		for id := range propc {
			if id == 3 {
				continue
			}
			time.Sleep(5 * time.Millisecond)
			w.Trigger(id, fmt.Sprintf("applied #%d", id))
		}
	}()

	for id := uint64(1); id <= 3; id++ {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		res, err := put(ctx, w, propc, id)
		cancel()
		fmt.Println(id, res, err, errors.Is(err, context.DeadlineExceeded))
	}
	fmt.Println("registry clean:", !w.IsRegistered(1) && !w.IsRegistered(3))
	w.Trigger(42, "nobody waiting") // must be a harmless no-op
}
