// Deadlines travel with the context:
//
//	ctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
//	defer cancel()
//
// A child can only SHORTEN its parent's deadline, never extend it.
// So if an HTTP request has 1s left and you call the database with a 5s
// timeout, the database call still gets at most 1s. gRPC even sends the
// remaining deadline across the network to the next server.
//
// ctx.Err() tells you why it ended:
//	context.Canceled          someone called cancel
//	context.DeadlineExceeded  time ran out
// Check with errors.Is, because callers usually wrap it.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// query simulates a database call that takes `cost` unless the ctx ends first.
func query(ctx context.Context, cost time.Duration) error {
	select {
	case <-time.After(cost):
		return nil
	case <-ctx.Done():
		return fmt.Errorf("query: %w", «ctx.Err()¦???»)
	}
}

func handle(parent context.Context, cost time.Duration) string {
	ctx, cancel := context.«WithTimeout¦???»(parent, 5*time.Second) // our own generous limit
	«defer cancel()¦// ???»
	err := query(ctx, cost)
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout: " + err.Error()
	case errors.Is(err, context.Canceled):
		return "canceled: " + err.Error()
	}
	return "error: " + err.Error()
}

func main() {
	// The incoming request only has 50ms budget.
	req, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	fmt.Println(handle(req, 5*time.Millisecond))
	fmt.Println(handle(req, 500*time.Millisecond)) // the parent's 50ms wins over our 5s

	dl, ok := req.Deadline()
	fmt.Println("has deadline:", ok, "in the past now:", time.Now().After(dl))

	userGone, cancelUser := context.WithCancel(context.Background())
	cancelUser() // the client disconnected
	fmt.Println(handle(userGone, time.Second))
}
