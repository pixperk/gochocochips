// [raft] Step 7: "I am not the leader, try n3".
//
// Clients may contact any server, but only the leader accepts writes.
// A follower should not just say "no", it should say WHO the leader is,
// so the client can retry there. hashicorp/raft has ErrNotLeader and
// Consul forwards requests; etcd clients get a leader hint too.
//
// We model it with an error TYPE carrying the hint, wrapped with
// context on the way up, and a client loop that uses errors.As to follow
// redirects. A sentinel ErrNoLeader covers "election in progress".
package main

import (
	"errors"
	"fmt"
)

var ErrNoLeader = errors.New("no leader elected")

type NotLeaderError struct {
	Leader string // empty if unknown
}

func (e *NotLeaderError) Error() string {
	if e.Leader == "" {
		return "not leader"
	}
	return "not leader, try " + e.Leader
}

// Unwrap lets errors.Is(err, ErrNoLeader) work when the hint is missing.
func (e *NotLeaderError) Unwrap() error {
	if e.Leader == "" {
		return «ErrNoLeader¦???»
	}
	return nil
}

type server struct {
	id, leader string
}

func (s *server) Put(k, v string) error {
	if s.id != s.leader {
		return fmt.Errorf("server %s: put %s: %w", s.id, k, &NotLeaderError{Leader: s.leader})
	}
	return nil
}

func clientPut(cluster map[string]*server, start, k, v string) string {
	target := start
	for hop := 0; hop < 3; hop++ {
		err := cluster[target].Put(k, v)
		if err == nil {
			return "stored via " + target
		}
		if errors.Is(err, ErrNoLeader) {
			return "no leader yet, back off: " + err.Error()
		}
		var nle *NotLeaderError
		if «errors.As(err, &nle)¦???» {
			fmt.Println("  redirect:", err)
			target = nle.Leader
			continue
		}
		return "failed: " + err.Error()
	}
	return "too many redirects"
}

func main() {
	cluster := map[string]*server{
		"n1": {"n1", "n3"}, "n2": {"n2", "n3"}, "n3": {"n3", "n3"},
	}
	fmt.Println(clientPut(cluster, "n1", "a", "1"))
	fmt.Println(clientPut(cluster, "n3", "a", "1"))
	electing := map[string]*server{"n1": {"n1", ""}}
	fmt.Println(clientPut(electing, "n1", "a", "1"))
}
