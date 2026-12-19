// gRPC PROPAGATES deadlines. When a client calls with a 100ms context, the
// remaining time travels in the request headers (grpc-timeout), and the
// server's ctx has that same deadline. If the server calls another
// service with that ctx, the budget keeps shrinking across hops.
//
// So servers should:
//   * pass ctx into every slow thing (DB queries, other RPCs)
//   * stop early when ctx is done instead of burning CPU for nobody
//
// and clients should always set a deadline. etcd's client sets one on
// every request; a gRPC call with no deadline can wait forever.
// The code for "ran out of time" is codes.DeadlineExceeded.
package main

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"
	"time"

	"github.com/pixperk/gochocochips/exercises/eco/gen/kvpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type slowServer struct {
	kvpb.UnimplementedKVServer
	abandoned atomic.Int32
}

func (s *slowServer) Get(ctx context.Context, req *kvpb.GetRequest) (*kvpb.GetResponse, error) {
	work := 10 * time.Millisecond
	if req.GetKey() == "slow" {
		work = 500 * time.Millisecond
	}
	select {
	case <-time.After(work):
		return &kvpb.GetResponse{Value: "value of " + req.GetKey()}, nil
	case <-«ctx.Done()¦???»:
		s.abandoned.Add(1)
		return nil, status.FromContextError(ctx.Err()).Err()
	}
}

func main() {
	lis := bufconn.Listen(1 << 20)
	impl := &slowServer{}
	srv := grpc.NewServer()
	kvpb.RegisterKVServer(srv, impl)
	go srv.Serve(lis)
	defer srv.Stop()
	conn, _ := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer conn.Close()
	client := kvpb.NewKVClient(conn)

	for _, key := range []string{"fast", "slow"} {
		ctx, cancel := context.«WithTimeout(context.Background(), 100*time.Millisecond)¦???»
		start := time.Now()
		resp, err := client.Get(ctx, &kvpb.GetRequest{Key: key})
		cancel()
		if «status.Code(err) == codes.DeadlineExceeded¦???» {
			fmt.Printf("%s: deadline exceeded after ~100ms: %v\n", key, time.Since(start) < 300*time.Millisecond)
			continue
		}
		fmt.Println(key+":", resp.GetValue(), err)
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println("server stopped work it no longer needed:", impl.abandoned.Load())
}
