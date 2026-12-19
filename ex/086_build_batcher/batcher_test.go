package batcher

import (
	"slices"
	"sync"
	"testing"
	"time"
)

type recorder struct {
	mu      sync.Mutex
	batches [][]int
}

func (r *recorder) flush(b []int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.batches = append(r.batches, b)
}

func (r *recorder) get() [][]int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.batches)
}

func TestBatcher(t *testing.T) {
	t.Run("flushes by size", func(t *testing.T) {
		r := &recorder{}
		b := New(3, time.Hour, r.flush)
		for i := 1; i <= 6; i++ {
			b.Add(i)
		}
		time.Sleep(20 * time.Millisecond)
		got := r.get()
		if len(got) != 2 || !slices.Equal(got[0], []int{1, 2, 3}) || !slices.Equal(got[1], []int{4, 5, 6}) {
			t.Fatalf("batches = %v, want [[1 2 3] [4 5 6]] without waiting for the timer", got)
		}
		b.Close()
	})
	t.Run("flushes by time", func(t *testing.T) {
		r := &recorder{}
		b := New(100, 30*time.Millisecond, r.flush)
		b.Add(1)
		b.Add(2)
		time.Sleep(10 * time.Millisecond)
		if len(r.get()) != 0 {
			t.Fatal("flushed too early")
		}
		time.Sleep(60 * time.Millisecond)
		got := r.get()
		if len(got) != 1 || !slices.Equal(got[0], []int{1, 2}) {
			t.Fatalf("after maxWait, batches = %v, want [[1 2]]", got)
		}
		b.Close()
	})
	t.Run("close flushes the remainder", func(t *testing.T) {
		r := &recorder{}
		b := New(10, time.Hour, r.flush)
		b.Add(7)
		b.Add(8)
		b.Close()
		got := r.get()
		if len(got) != 1 || !slices.Equal(got[0], []int{7, 8}) {
			t.Fatalf("after Close, batches = %v, want [[7 8]]", got)
		}
	})
	t.Run("no empty flushes", func(t *testing.T) {
		r := &recorder{}
		b := New(2, 10*time.Millisecond, r.flush)
		b.Add(1)
		b.Add(2) // size flush
		time.Sleep(40 * time.Millisecond)
		b.Close()
		for _, batch := range r.get() {
			if len(batch) == 0 {
				t.Fatal("flush called with an empty batch")
			}
		}
		if n := len(r.get()); n != 1 {
			t.Fatalf("got %d flushes, want 1", n)
		}
	})
	t.Run("batches do not share memory", func(t *testing.T) {
		r := &recorder{}
		b := New(2, time.Hour, r.flush)
		for i := 1; i <= 4; i++ {
			b.Add(i)
		}
		b.Close()
		got := r.get()
		if len(got) != 2 || got[0][0] != 1 || got[0][1] != 2 {
			t.Fatalf("first batch was overwritten by a later one: %v", got)
		}
	})
	t.Run("timer restarts per batch", func(t *testing.T) {
		r := &recorder{}
		b := New(100, 40*time.Millisecond, r.flush)
		b.Add(1)
		time.Sleep(60 * time.Millisecond) // first batch flushed by time
		b.Add(2)
		time.Sleep(15 * time.Millisecond)
		if n := len(r.get()); n != 1 {
			t.Fatalf("second batch flushed after only 15ms; the timer should restart when a new batch begins (flushes=%d)", n)
		}
		b.Close()
	})
	t.Run("concurrent adders, nothing lost", func(t *testing.T) {
		r := &recorder{}
		b := New(7, 5*time.Millisecond, r.flush)
		var wg sync.WaitGroup
		for g := 0; g < 10; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < 100; i++ {
					b.Add(g*1000 + i)
				}
			}()
		}
		wg.Wait()
		b.Close()
		total := 0
		for _, batch := range r.get() {
			if len(batch) > 7 {
				t.Fatalf("batch larger than maxSize: %d", len(batch))
			}
			total += len(batch)
		}
		if total != 1000 {
			t.Fatalf("flushed %d items, want 1000", total)
		}
	})
}
