// Redis with github.com/redis/go-redis/v9, the official Go client.
// We run against miniredis: a real Redis protocol server, in-process,
// so nothing to install. Your code cannot tell the difference.
//
// Every command returns a *Cmd. Call .Result() for (value, error) or
// .Err() for just the error. The one special error to know:
//
//	val, err := rdb.Get(ctx, "k").Result()
//	if errors.Is(err, redis.Nil) { /* key does not exist, not a failure */ }
//
// Keys can expire: Set(ctx, k, v, 30*time.Second). miniredis lets us
// FastForward time instead of sleeping.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func main() {
	mr, err := miniredis.Run()
	if err != nil {
		panic(err)
	}
	defer mr.Close()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()
	ctx := context.Background()

	fmt.Println(rdb.Ping(ctx).Val())

	// A session that lives for 30 minutes.
	err = rdb.Set(ctx, "session:7f3a", "user=aswi", «30*time.Minute¦???»).Err()
	fmt.Println("set:", err)
	v, err := rdb.Get(ctx, "session:7f3a").Result()
	fmt.Println("get:", v, err)
	ttl, _ := rdb.TTL(ctx, "session:7f3a").Result()
	fmt.Println("ttl:", ttl)

	mr.FastForward(31 * time.Minute)
	_, err = rdb.Get(ctx, "session:7f3a").Result()
	if «errors.Is(err, redis.Nil)¦???» {
		fmt.Println("expired: session gone")
	}

	// Atomic counters: INCR is safe with any number of concurrent clients.
	for range 3 {
		rdb.Incr(ctx, "pageviews")
	}
	n, _ := rdb.«IncrBy(ctx, "pageviews", 10)¦???».Result()
	fmt.Println("pageviews:", n)

	// Hashes store small objects field by field.
	rdb.HSet(ctx, "node:n1", "addr", "10.0.0.1:2380", "role", "leader")
	h, _ := rdb.HGetAll(ctx, "node:n1").Result()
	fmt.Println(h["addr"], h["role"])
}
