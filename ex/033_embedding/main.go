// Embedding: put a type inside a struct WITHOUT a field name, and its
// methods get promoted to the outer type. It is composition, not
// inheritance: the inner value does not know it is embedded.
//
//	type metricsStore struct {
//	    Store          // embedded interface: all of Store's methods promoted
//	    puts int
//	}
//
// Then override just the method you care about. This decorator style is
// how Prometheus instrumented handlers and tracing wrappers are built.
package main

import "fmt"

type Store interface {
	Get(k string) (string, bool)
	Put(k, v string)
	Delete(k string)
}

type mapStore map[string]string

func (m mapStore) Get(k string) (string, bool) { v, ok := m[k]; return v, ok }
func (m mapStore) Put(k, v string)             { m[k] = v }
func (m mapStore) Delete(k string)             { delete(m, k) }

type metricsStore struct {
	«Store¦???» // embed the interface
	puts, gets int
}

// Override Put: count, then delegate to the embedded Store.
func (s *metricsStore) Put(k, v string) {
	s.puts++
	s.«Store.Put(k, v)¦???»
}

func (s *metricsStore) Get(k string) (string, bool) {
	s.gets++
	return s.Store.Get(k)
}

func main() {
	var st Store = &metricsStore{Store: mapStore{}}
	st.Put("a", "1")
	st.Put("b", "2")
	st.Delete("a") // promoted, we never wrote Delete for metricsStore
	_, okA := st.Get("a")
	v, okB := st.Get("b")
	m := st.(*metricsStore)
	fmt.Println(okA, v, okB, "puts:", m.puts, "gets:", m.gets)
}
