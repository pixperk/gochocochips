// A distributed lock in Redis, done carefully.
//
// Acquire:  SET lock:<name> <random-token> NX PX <ttl>
//   NX   only if it does not exist (so only one holder)
//   PX   auto-expire, so a crashed holder does not block everyone forever
//   the random token proves who holds it
//
// Release: NOT a plain DEL. Picture this: A takes the lock, pauses (GC,
// slow disk) longer than the TTL, the lock expires, B takes it, A wakes
// up and DELs... B's lock. Release must be "delete only if the value is
// still MY token", atomically, so it is a Lua script run by Redis:
//
//	if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end
//
// And a warning from Martin Kleppmann's "How to do distributed locking"
// (2016): a lease-based lock is an EFFICIENCY tool. For correctness the
// protected resource must also reject stale holders, with FENCING TOKENS
// (an increasing number checked by the storage). Raft's terms are exactly
// that kind of fencing.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

var ErrNotHeld = errors.New("lock not held")

var release = redis.NewScript(`
if redis.call("get", KEYS[1]) == ARGV[1] then
  return redis.call("del", KEYS[1])
end
return 0`)

type Lock struct {
	rdb   *redis.Client
	key   string
	token string
}

func Acquire(ctx context.Context, rdb *redis.Client, name string, ttl time.Duration) (*Lock, bool, error) {
	b := make([]byte, 16)
	rand.Read(b)
	tok := hex.EncodeToString(b)
	ok, err := rdb.«SetNX(ctx, "lock:"+name, tok, ttl)¦Set(ctx, "lock:"+name, tok, ttl)».Result()
	if err != nil || !ok {
		return nil, false, err
	}
	return &Lock{rdb: rdb, key: "lock:" + name, token: tok}, true, nil
}

func (l *Lock) Release(ctx context.Context) error {
	n, err := release.Run(ctx, l.rdb, []string{l.key}, «l.token¦???»).Int()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotHeld
	}
	return nil
}

func main() {
	mr, _ := miniredis.Run()
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	ctx := context.Background()

	a, ok, _ := Acquire(ctx, rdb, "compaction", 10*time.Second)
	fmt.Println("A acquired:", ok)
	_, ok, _ = Acquire(ctx, rdb, "compaction", 10*time.Second)
	fmt.Println("B acquired while A holds it:", ok)

	mr.FastForward(11 * time.Second) // A stalls past its lease
	b, ok, _ := Acquire(ctx, rdb, "compaction", 10*time.Second)
	fmt.Println("B acquired after expiry:", ok)

	err := a.Release(ctx) // A wakes up and tries to release
	fmt.Println("A release:", err)
	still, _ := rdb.Get(ctx, "lock:compaction").Result()
	fmt.Println("B still holds it:", still == b.token)
	fmt.Println("B release:", b.Release(ctx))
}
