// Cache-aside, the most common caching pattern:
//
//	1. look in the cache
//	2. on a miss, load from the source of truth (database, chocodb ...)
//	3. store it in the cache with a TTL, return it
//
// Two production details:
//   * TTL jitter so thousands of keys do not expire in the same second
//   * singleflight (exercise 095, now the real golang.org/x/sync package)
//     so a hot key's miss triggers ONE load, not one per request
//
// Values are JSON in this example. Redis strings are just bytes.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Repo struct {
	rdb   *redis.Client
	group singleflight.Group
	loads atomic.Int32
}

func (r *Repo) loadFromDB(ctx context.Context, id int) (User, error) {
	r.loads.Add(1)
	time.Sleep(20 * time.Millisecond)
	return User{ID: id, Name: fmt.Sprintf("user-%d", id)}, nil
}

func (r *Repo) Get(ctx context.Context, id int) (User, error) {
	key := fmt.Sprintf("user:%d", id)
	if b, err := r.rdb.Get(ctx, key).Bytes(); err == nil {
		var u User
		return u, json.Unmarshal(b, &u)
	} else if !errors.Is(err, redis.Nil) {
		return User{}, err // Redis is down: a real service might fall through to the DB
	}
	v, err, _ := r.group.«Do(key, func() (any, error) {¦???(key, func() (any, error) {»
		u, err := r.loadFromDB(ctx, id)
		if err != nil {
			return nil, err
		}
		b, _ := json.Marshal(u)
		ttl := 10*time.Minute + time.Duration(id%60)*time.Second // jitter
		return u, r.rdb.Set(ctx, key, «b¦u», ttl).Err()
	})
	if err != nil {
		return User{}, err
	}
	return v.(User), nil
}

func main() {
	mr, _ := miniredis.Run()
	defer mr.Close()
	repo := &Repo{rdb: redis.NewClient(&redis.Options{Addr: mr.Addr()})}
	ctx := context.Background()

	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if u, err := repo.Get(ctx, 42); err != nil || u.Name != "user-42" {
				panic(fmt.Sprint(u, err))
			}
		}()
	}
	wg.Wait()
	fmt.Println("db loads for 50 concurrent misses:", repo.loads.Load())

	u, _ := repo.Get(ctx, 42)
	fmt.Println("cached:", u.Name, "loads:", repo.loads.Load())
	raw, _ := mr.Get("user:42")
	fmt.Println("stored as:", raw)

	mr.FastForward(11 * time.Minute)
	repo.Get(ctx, 42)
	fmt.Println("after expiry, loads:", repo.loads.Load())
}
