// A SENTINEL error is a package-level error value that callers can test
// for. etcd's raft package has a few:
//
//	var ErrProposalDropped = errors.New("raft proposal dropped")
//	var ErrStopped = errors.New("raft: stopped")
//
// Callers compare with errors.Is(err, ErrStopped), which also looks
// through wrapped errors (next exercise). Comparing error STRINGS is a
// bug waiting to happen: messages change, values do not.
package main

import (
	"errors"
	"fmt"
)

var (
	«ErrProposalDropped = errors.New("raft proposal dropped")¦ErrProposalDropped = ???»
	ErrStopped         = errors.New("raft: stopped")
)

type node struct {
	stopped bool
	leader  string
}

func (n *node) Propose(cmd string) error {
	if n.stopped {
		return ErrStopped
	}
	if n.leader == "" {
		return ErrProposalDropped // no leader known, nobody to forward to
	}
	return nil
}

func submit(n *node, cmd string) string {
	err := n.Propose(cmd)
	switch {
	case err == nil:
		return "accepted"
	case errors.Is(err, «ErrProposalDropped¦???»):
		return "dropped, retry after an election"
	case errors.Is(err, ErrStopped):
		return "node is shutting down, give up"
	}
	return "unexpected: " + err.Error()
}

func main() {
	fmt.Println(submit(&node{leader: "n1"}, "set a 1"))
	fmt.Println(submit(&node{}, "set a 1"))
	fmt.Println(submit(&node{stopped: true}, "set a 1"))
	fmt.Println(ErrProposalDropped)
}
