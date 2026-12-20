«package shardmap

import (
	"hash/fnv"
	"slices"
	"sync"
)

type shard[V any] struct {
	mu sync.RWMutex
	m  map[string]V
}

// Map is a concurrency-safe map split into independently locked shards.
type Map[V any] struct {
	shards []*shard[V]
}

// New creates a map with the given number of shards.
func New[V any](shards int) *Map[V] {
	shards = max(shards, 1)
	m := &Map[V]{shards: make([]*shard[V], shards)}
	for i := range m.shards {
		m.shards[i] = &shard[V]{m: map[string]V{}}
	}
	return m
}

// ShardOf returns the shard index for key.
func (m *Map[V]) ShardOf(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() % uint32(len(m.shards)))
}

func (m *Map[V]) shard(key string) *shard[V] { return m.shards[m.ShardOf(key)] }

// Set stores v under key.
func (m *Map[V]) Set(key string, v V) {
	s := m.shard(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = v
}

// Get returns the value for key.
func (m *Map[V]) Get(key string) (V, bool) {
	s := m.shard(key)
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[key]
	return v, ok
}

// Delete removes key.
func (m *Map[V]) Delete(key string) {
	s := m.shard(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, key)
}

// Update atomically replaces the value for key with fn(old, ok).
func (m *Map[V]) Update(key string, fn func(old V, ok bool) V) {
	s := m.shard(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.m[key]
	s.m[key] = fn(old, ok)
}

// Len counts all entries.
func (m *Map[V]) Len() int {
	n := 0
	for _, s := range m.shards {
		s.mu.RLock()
		n += len(s.m)
		s.mu.RUnlock()
	}
	return n
}

// Keys returns all keys sorted.
func (m *Map[V]) Keys() []string {
	var keys []string
	for _, s := range m.shards {
		s.mu.RLock()
		for k := range s.m {
			keys = append(keys, k)
		}
		s.mu.RUnlock()
	}
	slices.Sort(keys)
	return keys
}
¦package shardmap

// Read README.md, then build the sharded map here.
»
