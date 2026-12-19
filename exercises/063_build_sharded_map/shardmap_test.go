package shardmap

import (
	"fmt"
	"slices"
	"sync"
	"testing"
)

func TestShardMap(t *testing.T) {
	t.Run("set get delete", func(t *testing.T) {
		m := New[int](8)
		m.Set("a", 1)
		if v, ok := m.Get("a"); !ok || v != 1 {
			t.Fatalf("Get(a) = %v, %v", v, ok)
		}
		m.Delete("a")
		if _, ok := m.Get("a"); ok {
			t.Fatal("a should be gone")
		}
	})
	t.Run("zero shards means one", func(t *testing.T) {
		m := New[string](0)
		m.Set("x", "y")
		if v, _ := m.Get("x"); v != "y" {
			t.Fatal("New(0) must still work")
		}
	})
	t.Run("keys sorted and len", func(t *testing.T) {
		m := New[int](4)
		for _, k := range []string{"pear", "apple", "fig", "kiwi"} {
			m.Set(k, len(k))
		}
		if got := m.Keys(); !slices.Equal(got, []string{"apple", "fig", "kiwi", "pear"}) {
			t.Fatalf("Keys = %v", got)
		}
		if m.Len() != 4 {
			t.Fatalf("Len = %d", m.Len())
		}
	})
	t.Run("keys spread across shards", func(t *testing.T) {
		m := New[int](16)
		used := map[int]bool{}
		for i := range 1000 {
			idx := m.ShardOf(fmt.Sprint("key-", i))
			if idx < 0 || idx >= 16 {
				t.Fatalf("ShardOf out of range: %d", idx)
			}
			used[idx] = true
		}
		if len(used) < 12 {
			t.Fatalf("only %d of 16 shards used, is the hash applied?", len(used))
		}
	})
	t.Run("concurrent update is atomic", func(t *testing.T) {
		m := New[int](8)
		var wg sync.WaitGroup
		for g := 0; g < 20; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < 500; i++ {
					m.Update(fmt.Sprint("counter-", i%5), func(old int, ok bool) int { return old + 1 })
				}
			}()
		}
		wg.Wait()
		for i := range 5 {
			if v, _ := m.Get(fmt.Sprint("counter-", i)); v != 2000 {
				t.Fatalf("counter-%d = %d, want 2000 (lost updates?)", i, v)
			}
		}
	})
	t.Run("concurrent mixed access", func(t *testing.T) {
		m := New[string](4)
		var wg sync.WaitGroup
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := 0; i < 300; i++ {
					k := fmt.Sprint(g, "-", i)
					m.Set(k, k)
					m.Get(k)
					if i%3 == 0 {
						m.Delete(k)
					}
					m.Len()
				}
			}()
		}
		wg.Wait()
		if m.Len() != 8*200 {
			t.Fatalf("Len = %d, want %d", m.Len(), 8*200)
		}
	})
}
