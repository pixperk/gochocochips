// [raft] Step 17: Raft over gRPC.
//
// In the capstone, servers called each other through a simulated network.
// In production they talk over the wire. etcd's raft peers use HTTP
// transport (rafthttp), TiKV and CockroachDB use gRPC. The pattern:
//
//   - a gRPC SERVER adapter: receives RequestVoteRequest, converts it to
//     the Raft library's own types, calls the handler, converts back
//   - a CLIENT transport: one connection per peer, every call with a
//     short deadline (a heartbeat that takes longer than an election
//     timeout is useless)
//
// The Raft "node" here is a tiny stand-in with the vote rules from
// exercise 129. Wire it up.
package main

import (
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/pixperk/gochocochips/exercises/eco/gen/kvpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// node is the Raft side, with plain Go types.
type node struct {
	mu       sync.Mutex
	id       int
	term     int
	votedFor int
	slow     bool
}

func (n *node) handleVote(term, candidate int) (int, bool) {
	if n.slow {
		time.Sleep(300 * time.Millisecond) // overloaded disk
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if term > n.term {
		n.term, n.votedFor = term, -1
	}
	if term < n.term || (n.votedFor != -1 && n.votedFor != candidate) {
		return n.term, false
	}
	n.votedFor = candidate
	return n.term, true
}

// raftServer adapts gRPC to the node.
type raftServer struct {
	kvpb.UnimplementedRaftServer
	n *node
}

func (s *raftServer) RequestVote(ctx context.Context, req *kvpb.RequestVoteRequest) (*kvpb.RequestVoteResponse, error) {
	term, granted := s.n.handleVote(int(req.GetTerm()), int(req.GetCandidateId()))
	return &kvpb.RequestVoteResponse{Term: «int64(term)¦term», VoteGranted: granted}, nil
}

// transport holds one client per peer.
type transport struct {
	peers map[int]kvpb.RaftClient
}

func (t *transport) RequestVote(peer, term, candidate int) (int, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), «50*time.Millisecond¦time.Hour»)
	defer cancel()
	resp, err := t.peers[peer].RequestVote(ctx, &kvpb.RequestVoteRequest{Term: int64(term), CandidateId: int64(candidate)})
	if err != nil {
		return 0, false, err
	}
	return int(resp.GetTerm()), resp.GetVoteGranted(), nil
}

func startPeer(n *node) kvpb.RaftClient {
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	kvpb.«RegisterRaftServer(srv, &raftServer{n: n})¦???»
	go srv.Serve(lis)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	return kvpb.NewRaftClient(conn)
}

func main() {
	t := &transport{peers: map[int]kvpb.RaftClient{
		2: startPeer(&node{id: 2, term: 4, votedFor: -1}),
		3: startPeer(&node{id: 3, term: 4, votedFor: -1, slow: true}),
		4: startPeer(&node{id: 4, term: 9, votedFor: -1}),
	}}
	start := time.Now()
	for _, p := range []int{2, 3, 4} {
		term, granted, err := t.RequestVote(p, 5, 1)
		if err != nil {
			fmt.Printf("peer %d: %s\n", p, status.Code(err))
			continue
		}
		fmt.Printf("peer %d: term=%d granted=%v\n", p, term, granted)
	}
	fmt.Println("did not wait on the slow peer:", time.Since(start) < 250*time.Millisecond)
}
