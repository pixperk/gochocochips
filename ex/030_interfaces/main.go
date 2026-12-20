// An interface is a set of method signatures. Any type that has those
// methods satisfies it. No "implements" keyword, ever.
//
//	type Store interface {
//	    Get(key string) (string, bool)
//	    Put(key, value string)
//	}
//
// Go proverb: "The bigger the interface, the weaker the abstraction."
// io.Reader has ONE method and half the standard library speaks it.
//
// etcd, Kubernetes and many others add a compile-time check next to an
// implementation, so a missing method fails the build right there:
//
//	var _ Store = (*memStore)(nil)
package main

import (
	"fmt"
	"strings"
)

type Store interface {
	Get(key string) (string, bool)
	Put(key, value string)
}

type memStore struct{ m map[string]string }

func newMemStore() *memStore { return &memStore{m: map[string]string{}} }

func (s *memStore) Get(k string) (string, bool) { v, ok := s.m[k]; return v, ok }
func (s *memStore) Put(k, v string)            { s.m[k] = v }

// upperStore stores everything upper-cased. It is ALSO a Store.
type upperStore struct{ inner Store }

func (u upperStore) Get(k string) (string, bool) { return u.inner.Get(k) }
«func (u upperStore) Put(k, v string) { u.inner.Put(k, strings.ToUpper(v)) }¦// ??? upperStore is missing a method»

// Compile-time proof that both types satisfy Store.
var _ Store = (*memStore)(nil)
var _ Store = «upperStore{}¦???»

func fill(s Store) {
	s.Put("greeting", "hello")
	s.Put("lang", "go")
}

func main() {
	stores := []Store{newMemStore(), upperStore{inner: newMemStore()}}
	for _, s := range stores {
		fill(s)
		v, _ := s.Get("greeting")
		_, ok := s.Get("missing")
		fmt.Println(v, ok)
	}
}
