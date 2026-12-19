// [raft] Step 10: never hold the lock while calling out.
//
// This program compiles and then dies with:
//
//	fatal error: all goroutines are asleep - deadlock!
//
// The leader locks its state to send heartbeats. Each "peer" answers
// synchronously, and the leader's reply handler locks the state too.
// Go's sync.Mutex is NOT reentrant: locking it twice from the same
// goroutine blocks forever.
//
// In real Raft the same bug appears as an RPC that waits on a lock held
// by the caller, sometimes across two servers (A waits for B which waits
// for A). The rule from the MIT 6.5840 guidance and every production
// codebase: copy what you need while holding the lock, UNLOCK, then do the
// slow or re-entrant thing (network calls, channel sends, callbacks).
//
// Fix broadcastHeartbeat. Do not change handleReply.
package main

import (
	"fmt"
	"slices"
	"sync"
)

type reply struct {
	from    string
	term    int
	success bool
}

type peer struct {
	id   string
	term int
}

func (p *peer) AppendEntries(term int, leader string) reply {
	if term >= p.term {
		p.term = term
		return reply{p.id, p.term, true}
	}
	return reply{p.id, p.term, false}
}

type Leader struct {
	mu    sync.Mutex
	id    string
	term  int
	peers []*peer
	acks  int
	state string
}

func (l *Leader) handleReply(r reply) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if r.term > l.term { // someone has a newer term: step down
		l.term, l.state = r.term, "follower"
		return
	}
	if r.success {
		l.acks++
	}
}

func (l *Leader) broadcastHeartbeat() {
«	l.mu.Lock()
	term, id, peers := l.term, l.id, slices.Clone(l.peers)
	l.mu.Unlock()
¦	l.mu.Lock()
	defer l.mu.Unlock()
	term, id, peers := l.term, l.id, l.peers
»
	for _, p := range peers {
		l.handleReply(p.AppendEntries(term, id))
	}
}

func main() {
	l := &Leader{id: "n1", term: 3, state: "leader",
		peers: []*peer{{"n2", 2}, {"n3", 3}}}
	l.broadcastHeartbeat()
	fmt.Println(l.state, l.term, "acks:", l.acks)

	l.peers = append(l.peers, &peer{"n4", 5}) // n4 lived through a newer election
	l.broadcastHeartbeat()
	fmt.Println(l.state, l.term, "acks:", l.acks)
}
