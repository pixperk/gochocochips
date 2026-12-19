// Interceptors are gRPC middleware (exercise 115, again). A unary server
// interceptor wraps every call:
//
//	func(ctx context.Context, req any, info *grpc.UnaryServerInfo,
//	     handler grpc.UnaryHandler) (any, error)
//
// Call handler(ctx, req) to continue, or return an error to stop.
// Request headers are METADATA: the client attaches them with
// metadata.AppendToOutgoingContext, the server reads them with
// metadata.FromIncomingContext. Auth, tracing (OpenTelemetry) and request
// logging are all interceptors in real services (see go-grpc-middleware).
//
// Below: a server that requires "authorization: Bearer <token>", logs
// every call, and a client interceptor that attaches the token for you.
package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net"
	"strings"

	"github.com/pixperk/gochocochips/exercises/eco/gen/kvpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const token = "choco-secret"

type kv struct{ kvpb.UnimplementedKVServer }

func (kv) Get(ctx context.Context, r *kvpb.GetRequest) (*kvpb.GetResponse, error) {
	return &kvpb.GetResponse{Value: "v-" + r.GetKey()}, nil
}

func authInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	md, _ := metadata.«FromIncomingContext(ctx)¦???»
	vals := md.Get("authorization") // keys are lower-case
	if len(vals) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing token")
	}
	got := strings.TrimPrefix(vals[0], "Bearer ")
	if subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
		return nil, status.Error(«codes.Unauthenticated¦???», "bad token")
	}
	return «handler(ctx, req)¦???»
}

func logInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	resp, err := handler(ctx, req)
	fmt.Printf("  server log: %s code=%s\n", info.FullMethod, status.Code(err))
	return resp, err
}

// withToken is a client interceptor that adds the token to every call.
func withToken(tok string) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+tok)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func dial(lis *bufconn.Listener, opts ...grpc.DialOption) kvpb.KVClient {
	opts = append(opts,
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	conn, err := grpc.NewClient("passthrough:///bufnet", opts...)
	if err != nil {
		panic(err)
	}
	return kvpb.NewKVClient(conn)
}

func main() {
	lis := bufconn.Listen(1 << 20)
	// Interceptors run in order: logging sees the result of auth.
	srv := grpc.NewServer(grpc.«ChainUnaryInterceptor(logInterceptor, authInterceptor)¦???»)
	kvpb.RegisterKVServer(srv, kv{})
	go srv.Serve(lis)
	defer srv.Stop()

	ctx := context.Background()
	_, err := dial(lis).Get(ctx, &kvpb.GetRequest{Key: "a"})
	fmt.Println("no token:", status.Code(err))
	_, err = dial(lis, grpc.WithUnaryInterceptor(withToken("guess"))).Get(ctx, &kvpb.GetRequest{Key: "a"})
	fmt.Println("wrong token:", status.Code(err))
	r, err := dial(lis, grpc.WithUnaryInterceptor(withToken(token))).Get(ctx, &kvpb.GetRequest{Key: "a"})
	fmt.Println("good token:", r.GetValue(), status.Code(err))
}
