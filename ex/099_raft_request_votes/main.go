// [raft] Step 13: asking for votes in parallel.
//
// A candidate sends RequestVote to every peer AT ONCE. It must not wait
// for slow or dead peers: as soon as a majority says yes, it is leader.
// If any reply carries a higher term, it steps down immediately.
//
// Shape (fan-out, then collect until decided):
//
//	votes := make(chan voteReply, len(peers))   // buffered: no leaks!
//	for _, p := range peers { go func() { votes <- p.RequestVote(args) }() }
//	granted := 1                                // vote for yourself
//	for range peers {
//	    r := <-votes
//	    ...decide as early as possible...
//	}
package main

import (
	"fmt"
	"time"
)

type voteReply struct {
	from    string
	term    int
	granted bool
}

type peer struct {
	id      string
	term    int
	delay   time.Duration
	grant   bool
}

func (p peer) RequestVote(term int) voteReply {
	time.Sleep(p.delay)
	if p.term > term {
		return voteReply{p.id, p.term, false}
	}
	return voteReply{p.id, term, p.grant}
}

func runElection(term int, peers []peer) string {
	votes := make(chan voteReply, «len(peers)¦???»)
	for _, p := range peers {
		go func() { votes <- p.RequestVote(term) }()
	}
	clusterSize := len(peers) + 1
	granted := 1 // our own vote
	for range peers {
		r := <-votes
		if r.term > term {
			return fmt.Sprintf("step down: %s is in term %d", r.from, r.term)
		}
		if r.granted {
			granted++
		}
		if granted > clusterSize/2 {
			return fmt.Sprintf("leader for term %d with %d votes", term, «granted¦???»)
		}
	}
	return "lost election, will retry"
}

func main() {
	start := time.Now()
	fmt.Println(runElection(5, []peer{
		{"n2", 4, 2 * time.Millisecond, true},
		{"n3", 4, 3 * time.Millisecond, true},
		{"n4", 4, 2 * time.Second, true}, // partitioned, effectively dead
		{"n5", 4, 2 * time.Second, true},
	}))
	fmt.Println("did not wait for dead peers:", time.Since(start) < time.Second)

	fmt.Println(runElection(5, []peer{
		{"n2", 9, time.Millisecond, false},
		{"n3", 4, 50 * time.Millisecond, true},
	}))
	fmt.Println(runElection(5, []peer{
		{"n2", 4, time.Millisecond, false},
		{"n3", 4, time.Millisecond, false},
	}))
}
