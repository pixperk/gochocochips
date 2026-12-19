// sync.RWMutex lets many READERS in at once, but a writer gets exclusive
// access. Great for read-heavy data like routing tables or member lists.
//
//	mu.RLock(); defer mu.RUnlock()   // readers
//	mu.Lock();  defer mu.Unlock()    // writers
//
// And the sneakiest mutex bug: COPYING a mutex. A value receiver copies
// the whole struct, mutex included, so every call locks its own private
// copy and nothing is protected. `go vet` reports "passes lock by value".
// Rule: types with a mutex get pointer receivers and are passed by pointer.
//
// This member list has both problems. choco runs it with -race.
package main

import (
	"fmt"
	"slices"
	"sync"
)

type Members struct {
	mu    sync.RWMutex
	addrs map[string]string
}

func (m «*Members¦Members») Set(id, addr string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addrs[id] = addr
}

func (m «*Members¦Members») Get(id string) (string, bool) {
	m.mu.«RLock()¦???»
	defer m.mu.RUnlock()
	a, ok := m.addrs[id]
	return a, ok
}

func (m *Members) IDs() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.addrs))
	for id := range m.addrs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func main() {
	m := &Members{addrs: map[string]string{}}
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Set(fmt.Sprintf("n%d", i), fmt.Sprintf("10.0.0.%d:2380", i))
		}()
	}
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.Get("n1")
		}()
	}
	wg.Wait()
	fmt.Println(m.IDs())
	addr, _ := m.Get("n3")
	fmt.Println(addr)
}
