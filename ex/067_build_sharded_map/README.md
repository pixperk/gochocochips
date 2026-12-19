# 067 · Build: a sharded concurrent map  `[build]`

One mutex around one big map works, until 64 cores all want it.
Then every goroutine queues behind the same lock. The classic fix is
**sharding**: split the keyspace into N independent maps, each with its
own lock. Two keys in different shards never contend.

You will find this design in bigcache, groupcache-style caches, the Go
runtime's own structures, and the `concurrent-map` package.
(`sync.Map` is another option, tuned for keys that are written once and
read many times. For write-heavy mixed workloads, shards usually win.)

```
key ──hash──► shard = hash % N
              ┌──────────────┐ ┌──────────────┐     ┌──────────────┐
              │ RWMutex      │ │ RWMutex      │ ... │ RWMutex      │
              │ map[string]V │ │ map[string]V │     │ map[string]V │
              └──────────────┘ └──────────────┘     └──────────────┘
```

The grader runs your code with the race detector when available.

## What to build (in `shardmap.go`, package `shardmap`)

1. `type Map[V any] struct { ... }` and
   `func New[V any](shards int) *Map[V]`.
   Each shard is a struct with a `sync.RWMutex` and a `map[string]V`.
   Use pointers to shards (`[]*shard[V]`) so no lock is ever copied.
   If `shards < 1`, use 1.

2. Pick the shard with FNV-1a from `hash/fnv`:
   `h := fnv.New32a(); h.Write([]byte(key)); idx := h.Sum32() % uint32(len(shards))`

3. Methods, each locking only ONE shard:
   - `Set(key string, v V)`
   - `Get(key string) (V, bool)` with a read lock
   - `Delete(key string)`
   - `Update(key string, fn func(old V, ok bool) V)` runs `fn` while
     holding the shard's write lock and stores its result. This makes
     read-modify-write (like incrementing a counter) atomic. A plain
     Get followed by Set would race.

4. `Len() int` adds up all shards (lock each one while reading it).

5. `Keys() []string` returns all keys **sorted** (use `slices.Sort`).

6. `ShardOf(key string) int` returns the index of the key's shard
   (the tests check that keys spread across shards).

## Done when

All tests pass, including the concurrent ones under `-race`.
