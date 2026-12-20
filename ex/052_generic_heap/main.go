// container/heap works on anything implementing heap.Interface
// (Len, Less, Swap, Push, Pop). Writing that boilerplate for every type
// is boring, so let's write it ONCE, generically, with a less function.
//
// A priority queue is how schedulers decide what runs next. The
// Kubernetes scheduler keeps pending pods in a heap ordered by priority,
// then by arrival time.
package main

import (
	"container/heap"
	"fmt"
)

type PQ[T any] struct {
	items []T
	less  func(a, b T) bool
}

// These five methods make *PQ[T] a heap.Interface.
func (q *PQ[T]) Len() int           { return len(q.items) }
func (q *PQ[T]) Less(i, j int) bool { return q.less(q.items[i], q.items[j]) }
func (q *PQ[T]) Swap(i, j int)      { q.items[i], q.items[j] = q.items[j], q.items[i] }
func (q *PQ[T]) Push(x any)         { q.items = append(q.items, x.(T)) }
func (q *PQ[T]) Pop() any {
	n := len(q.items)
	it := q.items[n-1]
	q.items = «q.items[:n-1]¦???»
	return it
}

// Typed helpers so callers never touch any.
func (q *PQ[T]) PushItem(x T) { heap.Push(q, x) }
func (q *PQ[T]) PopItem() T   { return heap.Pop(q).(«T¦???») }

type Pod struct {
	Name     string
	Priority int
	Seq      int // arrival order, breaks ties
}

func main() {
	q := &PQ[Pod]{less: func(a, b Pod) bool {
		if a.Priority != b.Priority {
			return a.Priority «>¦???» b.Priority // higher priority first
		}
		return a.Seq < b.Seq
	}}
	for i, p := range []Pod{{"batch-job", 0, 0}, {"coredns", 2000, 0}, {"web", 100, 0}, {"etcd", 2000, 0}, {"cron", 0, 0}} {
		p.Seq = i
		q.PushItem(p)
	}
	for q.Len() > 0 {
		p := q.PopItem()
		fmt.Println(p.Priority, p.Name)
	}
}
