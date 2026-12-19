// Some calls do not take a context: a blocking Read on a net.Conn, a
// sync.Cond Wait, a third-party library. context.AfterFunc (Go 1.21)
// runs a function when the context is done, which lets you UNBLOCK them:
//
//	stop := context.AfterFunc(ctx, func() { conn.SetReadDeadline(time.Now()) })
//	defer stop()     // unregister if we finish first
//
// The standard library's net package uses this trick internally.
// Here a "connection" blocks on Read until it is closed, and we make it
// respect a context.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

// fakeConn blocks in Read until Close is called.
type fakeConn struct{ closed chan struct{} }

func (c *fakeConn) Read(p []byte) (int, error) {
	<-c.closed
	return 0, io.EOF
}

func (c *fakeConn) Close() error { close(c.closed); return nil }

func readWithContext(ctx context.Context, c *fakeConn) error {
	stop := context.«AfterFunc(ctx, func() { c.Close() })¦???»
	defer stop()
	_, err := c.Read(make([]byte, 16))
	if ctx.Err() != nil {
		return fmt.Errorf("read: %w", ctx.Err())
	}
	return err
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := readWithContext(ctx, &fakeConn{closed: make(chan struct{})})
	fmt.Println(err)
	fmt.Println("timed out:", errors.Is(err, context.DeadlineExceeded), "quickly:", time.Since(start) < time.Second)

	// If we finish first, stop() unregisters the callback: it never runs.
	ran := false
	ctx2, cancel2 := context.WithCancel(context.Background())
	stop := context.AfterFunc(ctx2, func() { ran = true })
	«stop()¦// ???»
	cancel2()
	time.Sleep(5 * time.Millisecond)
	fmt.Println("callback ran:", ran)
}
