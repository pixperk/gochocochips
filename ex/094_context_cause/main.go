// ctx.Err() only says Canceled or DeadlineExceeded. WHY was it canceled?
// Go 1.20/1.21 added causes:
//
//	ctx, cancel := context.WithCancelCause(parent)
//	cancel(ErrLostLeadership)          // cancel with a reason
//	context.Cause(ctx)                 // ErrLostLeadership
//	ctx.Err()                          // still context.Canceled
//
//	context.WithTimeoutCause(parent, d, ErrSlowDisk)  // a reason for timeouts
//
// Kubernetes leader election is a good use: when a controller loses its
// lease, it cancels all work "because we lost leadership", and logs show
// the real reason instead of a bare "context canceled".
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrLostLease = errors.New("lost leader lease")
var ErrSlowFsync = errors.New("fsync exceeded 100ms budget")

func reconcile(ctx context.Context) error {
	<-ctx.Done()
	return fmt.Errorf("reconcile stopped: %w", «context.Cause(ctx)¦ctx.Err()»)
}

func main() {
	ctx, cancel := context.«WithCancelCause¦WithCancel»(context.Background())
	go func() {
		time.Sleep(5 * time.Millisecond)
		cancel(ErrLostLease)
	}()
	err := reconcile(ctx)
	fmt.Println(err)
	fmt.Println("lost lease?", errors.Is(err, ErrLostLease), "| ctx.Err():", ctx.Err())

	tctx, tcancel := context.WithTimeoutCause(context.Background(), 5*time.Millisecond, ErrSlowFsync)
	defer tcancel()
	fmt.Println(reconcile(tctx))
	fmt.Println(errors.Is(tctx.Err(), context.DeadlineExceeded))
}
