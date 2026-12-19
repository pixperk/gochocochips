package lru

import (
	"fmt"
	"slices"
	"testing"
)

func TestLRU(t *testing.T) {
	t.Run("get and put", func(t *testing.T) {
		c := New[string, int](2, nil)
		c.Put("a", 1)
		if v, ok := c.Get("a"); !ok || v != 1 {
			t.Fatalf("Get(a) = %v, %v; want 1, true", v, ok)
		}
		if v, ok := c.Get("zzz"); ok || v != 0 {
			t.Fatalf("Get(miss) = %v, %v; want 0, false", v, ok)
		}
	})
	t.Run("evicts least recently used", func(t *testing.T) {
		var evicted []string
		c := New(2, func(k string, v int) { evicted = append(evicted, fmt.Sprint(k, "=", v)) })
		c.Put("a", 1)
		c.Put("b", 2)
		c.Get("a") // a is now most recent, b is oldest
		c.Put("c", 3)
		if _, ok := c.Get("b"); ok {
			t.Error("b should have been evicted")
		}
		if !slices.Equal(evicted, []string{"b=2"}) {
			t.Errorf("onEvict calls = %v, want [b=2]", evicted)
		}
		if c.Len() != 2 {
			t.Errorf("Len = %d, want 2", c.Len())
		}
	})
	t.Run("update moves to front", func(t *testing.T) {
		c := New[string, int](3, nil)
		c.Put("a", 1)
		c.Put("b", 2)
		c.Put("c", 3)
		c.Put("a", 10)
		if got := c.Keys(); !slices.Equal(got, []string{"a", "c", "b"}) {
			t.Fatalf("Keys = %v, want [a c b]", got)
		}
		if v, _ := c.Get("a"); v != 10 {
			t.Fatalf("updated value = %d, want 10", v)
		}
		if c.Len() != 3 {
			t.Fatalf("updating must not grow the cache, Len = %d", c.Len())
		}
	})
	t.Run("keys order", func(t *testing.T) {
		c := New[int, string](3, nil)
		for i := 1; i <= 5; i++ {
			c.Put(i, "")
		}
		c.Get(3)
		if got := c.Keys(); !slices.Equal(got, []int{3, 5, 4}) {
			t.Fatalf("Keys = %v, want [3 5 4]", got)
		}
	})
	t.Run("remove", func(t *testing.T) {
		called := false
		c := New(2, func(string, int) { called = true })
		c.Put("a", 1)
		if !c.Remove("a") || c.Remove("a") {
			t.Fatal("Remove should return true once, then false")
		}
		if called {
			t.Fatal("Remove must not call onEvict")
		}
		if c.Len() != 0 {
			t.Fatal("Len should be 0 after Remove")
		}
	})
	t.Run("nil onEvict is fine", func(t *testing.T) {
		c := New[int, int](1, nil)
		c.Put(1, 1)
		c.Put(2, 2) // must not panic
	})
	t.Run("bad capacity panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("New with capacity 0 should panic")
			}
		}()
		New[int, int](0, nil)
	})
}
