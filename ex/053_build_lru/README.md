# 053 · Build: a generic LRU cache  `[build]`

Caches are everywhere: groupcache, hashicorp/golang-lru (used inside
Consul, Nomad, Vault), the dentry cache in Kubernetes' kubelet, and the
prefix cache that LLM servers like vLLM keep for repeated prompts.
LRU (Least Recently Used) evicts whatever was touched longest ago.

The classic design gives O(1) everything:

```
map[K]*list.Element ──► doubly linked list (front = most recent)
                        [ k3 ] <-> [ k1 ] <-> [ k7 ]   (back = evict next)
```

Go's `container/list` is a doubly linked list where each `*list.Element`
has a `Value any`. Store a small `entry[K, V]{key, value}` in it so you
know which map key to delete when evicting from the back.

## What to build (in `lru.go`, package `lru`)

1. `type Cache[K comparable, V any] struct { ... }` with a constructor
   `func New[K comparable, V any](capacity int, onEvict func(K, V)) *Cache[K, V]`.
   `onEvict` may be `nil`. Panic if `capacity <= 0` (a programmer error).

2. `func (c *Cache[K, V]) Get(key K) (V, bool)`
   Returns the value and `true`, and marks the key as most recently used.
   On a miss returns the zero value of `V` and `false`.

3. `func (c *Cache[K, V]) Put(key K, value V)`
   - Existing key: update the value and mark it most recently used.
   - New key: insert at the front. If that makes the cache exceed its
     capacity, remove the least recently used entry and call
     `onEvict(key, value)` for it (if not nil).

4. `func (c *Cache[K, V]) Len() int`

5. `func (c *Cache[K, V]) Keys() []K` returns keys from most to least
   recently used. (Handy for debugging and for the tests.)

6. `func (c *Cache[K, V]) Remove(key K) bool` deletes a key without
   calling `onEvict` and reports whether it existed.

Useful `container/list` calls: `list.New()`, `l.PushFront(v)`,
`l.MoveToFront(e)`, `l.Back()`, `l.Remove(e)`, `e.Value.(entry[K, V])`.

## Done when

All tests pass. Bonus thought (not graded): what would you need to make
this safe for concurrent use? You will learn that in chapter 07.
