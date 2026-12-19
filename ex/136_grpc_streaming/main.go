// Server streaming: one request, many responses. etcd's Watch API works
// like this: you ask for a key prefix and the server pushes every change,
// for as long as you keep the stream open. Kubernetes controllers sit on
// top of watches like that.
//
// Server side, the generated signature is:
//
//	Watch(req *kvpb.WatchRequest, stream kvpb.KV_WatchServer) error
//
// call stream.Send(ev) for each event; return nil to end the stream.
// stream.Context() is canceled when the client goes away: STOP then.
//
// Client side:
//
//	stream, err := client.Watch(ctx, req)
//	for { ev, err := stream.Recv(); if err == io.EOF { break } ... }
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/pixperk/gochocochips/exercises/eco/gen/kvpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type watcher struct {
	kvpb.UnimplementedKVServer
	history []*kvpb.Event
	stopped chan string
}

func (w *watcher) Watch(req *kvpb.WatchRequest, stream kvpb.KV_WatchServer) error {
	for _, ev := range w.history {
		if !strings.HasPrefix(ev.GetKey(), req.GetPrefix()) {
			continue
		}
		select {
		case <-stream.Context().Done():
			w.stopped <- "server noticed the client left"
			return stream.Context().Err()
		case <-time.After(5 * time.Millisecond): // events trickle in over time
		}
		if err := stream.«Send(ev)¦???»; err != nil {
			return err
		}
	}
	if req.GetPrefix() == "/forever/" {
		<-stream.Context().Done() // a real watch never ends on its own
		w.stopped <- "server noticed the client left"
		return status.FromContextError(stream.Context().Err()).Err()
	}
	return «nil¦???» // ends the stream: the client sees io.EOF
}

func main() {
	lis := bufconn.Listen(1 << 20)
	w := &watcher{stopped: make(chan string, 1), history: []*kvpb.Event{
		{Type: kvpb.Event_PUT, Key: "/pods/web", Value: "Pending", Version: 1},
		{Type: kvpb.Event_PUT, Key: "/nodes/a", Value: "Ready", Version: 2},
		{Type: kvpb.Event_PUT, Key: "/pods/web", Value: "Running", Version: 3},
		{Type: kvpb.Event_DELETE, Key: "/pods/web", Version: 4},
	}}
	srv := grpc.NewServer()
	kvpb.RegisterKVServer(srv, w)
	go srv.Serve(lis)
	defer srv.Stop()
	conn, _ := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer conn.Close()
	client := kvpb.NewKVClient(conn)

	stream, err := client.Watch(context.Background(), &kvpb.WatchRequest{Prefix: "/pods/"})
	if err != nil {
		panic(err)
	}
	for {
		ev, err := stream.Recv()
		if «errors.Is(err, io.EOF)¦???» {
			fmt.Println("stream ended")
			break
		}
		if err != nil {
			panic(err)
		}
		fmt.Printf("v%d %-6s %s %s\n", ev.GetVersion(), ev.GetType(), ev.GetKey(), ev.GetValue())
	}

	// A watch that never ends: the client cancels.
	ctx, cancel := context.WithCancel(context.Background())
	s2, _ := client.Watch(ctx, &kvpb.WatchRequest{Prefix: "/forever/"})
	go func() { time.Sleep(20 * time.Millisecond); cancel() }()
	_, err = s2.Recv()
	fmt.Println("client side:", status.Code(err) == codes.Canceled)
	fmt.Println(<-w.stopped)
}
