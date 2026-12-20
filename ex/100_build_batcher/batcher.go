«package batcher

import "time"

// Batcher groups items and flushes them by size or by age.
type Batcher[T any] struct {
	items chan T
	done  chan struct{}
}

// New starts a batcher.
func New[T any](maxSize int, maxWait time.Duration, flush func([]T)) *Batcher[T] {
	b := &Batcher[T]{items: make(chan T), done: make(chan struct{})}
	go func() {
		defer close(b.done)
		timer := time.NewTimer(maxWait)
		timer.Stop()
		var batch []T
		emit := func() {
			if len(batch) > 0 {
				flush(batch)
				batch = nil
			}
			timer.Stop()
		}
		for {
			select {
			case it, ok := <-b.items:
				if !ok {
					emit()
					return
				}
				if len(batch) == 0 {
					timer.Reset(maxWait)
				}
				batch = append(batch, it)
				if len(batch) >= maxSize {
					emit()
				}
			case <-timer.C:
				emit()
			}
		}
	}()
	return b
}

// Add queues an item.
func (b *Batcher[T]) Add(item T) { b.items <- item }

// Close flushes the remainder and waits for the goroutine to exit.
func (b *Batcher[T]) Close() {
	close(b.items)
	<-b.done
}
¦package batcher

// Read README.md, then build the batcher here.
»
