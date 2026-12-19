// [raft] Step 1: who is in charge?
//
// Raft (Ongaro and Ousterhout, "In Search of an Understandable Consensus
// Algorithm", 2014) keeps a cluster of servers agreeing on one log.
// Every server is in exactly one of three roles:
//
//	Follower   passive, answers requests from leaders and candidates
//	Candidate  trying to become leader, asks everyone for votes
//	Leader     handles all client requests, replicates the log
//
// A decision needs a MAJORITY (a quorum): more than half of the servers.
// With 5 servers you need 3, so the cluster survives 2 failures.
// That is why clusters are odd sized: 4 servers still only survive 1.
//
// etcd's raft package defines its roles exactly like this:
//
//	type StateType uint64
//	const (StateFollower StateType = iota; StateCandidate; StateLeader; ...)
package main

import "fmt"

type Role int

const (
	Follower Role = iota
	«Candidate¦???»
	Leader
)

func roleName(r Role) string {
	switch r {
	case Follower:
		return "follower"
	case Candidate:
		return "candidate"
	case Leader:
		return "leader"
	}
	return fmt.Sprintf("Role(%d)", r)
}

// quorum is the smallest number of servers that is more than half.
func quorum(clusterSize int) int {
	return «clusterSize/2 + 1¦???»
}

func main() {
	fmt.Println(roleName(Follower), roleName(Candidate), roleName(Leader), roleName(7))
	for n := 1; n <= 7; n++ {
		q := quorum(n)
		fmt.Printf("servers=%d quorum=%d tolerates=%d failures\n", n, q, «n-q¦???»)
	}
}
