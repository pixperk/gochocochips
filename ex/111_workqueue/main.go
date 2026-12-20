// The Kubernetes WORKQUEUE (k8s.io/client-go/util/workqueue) is the heart
// of every controller. Its guarantees are subtle and worth stealing:
//
//  1. An item is never processed by two workers at the same time.
//  2. Adding an item that is already queued is a no-op (deduplication).
//  3. Adding an item WHILE it is being processed marks it "dirty", and it
//     is queued again when the worker calls Done. No update is lost.
//
// It does this with a queue slice plus two sets, dirty and processing,
// and a sync.Cond so idle workers sleep in Get. This is a trimmed copy of
// the real implementation (queue.go). Fill in the four blanks.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Queue struct {
	mu           sync.Mutex
	cond         *sync.Cond
	queue        []string
	dirty        map[string]bool // needs processing
	processing   map[string]bool // currently held by a worker
	shuttingDown bool
}

func New() *Queue {
	q := &Queue{dirty: map[string]bool{}, processing: map[string]bool{}}
	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *Queue) Add(item string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.shuttingDown || q.dirty[item] {
		return
	}
	q.dirty[item] = true
	if «q.processing[item]¦???» {
		return // it will be re-queued by Done
	}
	q.queue = append(q.queue, item)
	q.cond.Signal()
}

func (q *Queue) Get() (item string, shutdown bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.queue) == 0 && !q.shuttingDown {
		«q.cond.Wait()¦???»
	}
	if len(q.queue) == 0 {
		return "", true
	}
	item, q.queue = q.queue[0], q.queue[1:]
	q.processing[item] = true
	delete(q.dirty, item)
	return item, false
}

func (q *Queue) Done(item string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.processing, item)
	if «q.dirty[item]¦???» {
		q.queue = append(q.queue, item)
		q.cond.Signal()
	}
}

func (q *Queue) ShutDown() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.shuttingDown = true
	«q.cond.Broadcast()¦???»
}

func (q *Queue) Len() int { q.mu.Lock(); defer q.mu.Unlock(); return len(q.queue) }

func main() {
	q := New()
	q.Add("default/web")
	q.Add("default/web") // dedup
	q.Add("default/db")
	fmt.Println("queued:", q.Len())

	item, _ := q.Get()
	q.Add(item) // updated while processing: not queued yet
	fmt.Println("while processing", item, "queued:", q.Len())
	q.Done(item)
	fmt.Println("after Done:", q.Len())

	// Workers: verify nobody processes the same key concurrently.
	var active sync.Map
	var violations, processed atomic.Int32
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				key, shutdown := q.Get()
				if shutdown {
					return
				}
				if _, busy := active.LoadOrStore(key, true); busy {
					violations.Add(1)
				}
				time.Sleep(time.Millisecond)
				active.Delete(key)
				processed.Add(1)
				q.Done(key)
			}
		}()
	}
	for i := range 200 {
		q.Add(fmt.Sprintf("default/pod-%d", i%10))
	}
	time.Sleep(100 * time.Millisecond)
	q.ShutDown()
	wg.Wait()
	fmt.Println("violations:", violations.Load(), "processed at least 12:", processed.Load() >= 12)
}
