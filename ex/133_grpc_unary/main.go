// gRPC: protobuf messages over HTTP/2, with code generated from a .proto
// file. etcd's client API, Kubernetes' container runtime interface (CRI),
// Docker's containerd and countless microservices speak it.
//
// Look at exercises/eco/proto/kv.proto, then exercises/eco/gen/kvpb/:
// protoc generated a KVServer interface for us to implement and a KVClient
// to call it with. We embed kvpb.UnimplementedKVServer so that adding an
// RPC to the .proto later does not break our build (forward compatibility).
//
// Errors in gRPC are STATUS CODES, not HTTP codes:
//
//	return nil, status.Error(codes.NotFound, "key not found")
//	...
//	status.Code(err) == codes.NotFound          // on the client
//
// bufconn gives us an in-memory listener, so no ports are needed.
package main

import (
	"context"
	"fmt"
	"net"
	"sync"

	"github.com/pixperk/gochocochips/exercises/eco/gen/kvpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type kvServer struct {
	kvpb.UnimplementedKVServer
	mu   sync.Mutex
	data map[string]*kvpb.GetResponse
}

func (s *kvServer) Put(ctx context.Context, req *kvpb.PutRequest) (*kvpb.PutResponse, error) {
	if req.GetKey() == "" {
		return nil, status.Error(«codes.InvalidArgument¦???», "key must not be empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.data[req.GetKey()]
	v := cur.GetVersion() + 1 // generated getters are nil-safe: GetVersion on nil returns 0
	s.data[req.GetKey()] = &kvpb.GetResponse{Value: req.GetValue(), Version: v}
	return &kvpb.PutResponse{Version: v}, nil
}

func (s *kvServer) Get(ctx context.Context, req *kvpb.GetRequest) (*kvpb.GetResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.data[req.GetKey()]
	if !ok {
		return nil, «status.Errorf(codes.NotFound, "key %q not found", req.GetKey())¦???»
	}
	return r, nil
}

func main() {
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	kvpb.«RegisterKVServer(srv, &kvServer{data: map[string]*kvpb.GetResponse{}})¦???»
	go srv.Serve(lis)
	defer srv.Stop()

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	client := kvpb.NewKVClient(conn)
	ctx := context.Background()

	p, err := client.Put(ctx, &kvpb.PutRequest{Key: "a", Value: "chocolate"})
	fmt.Println("put version", p.GetVersion(), err)
	p, _ = client.Put(ctx, &kvpb.PutRequest{Key: "a", Value: "chips"})
	fmt.Println("put version", p.GetVersion())
	g, err := client.Get(ctx, &kvpb.GetRequest{Key: "a"})
	fmt.Println("get", g.GetValue(), g.GetVersion(), err)

	_, err = client.Get(ctx, &kvpb.GetRequest{Key: "zzz"})
	fmt.Println("missing:", «status.Code(err)¦???», status.Convert(err).Message())
	_, err = client.Put(ctx, &kvpb.PutRequest{})
	fmt.Println("empty key:", status.Code(err))
}
