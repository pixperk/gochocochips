// A select with a default case NEVER blocks: if nothing is ready, default
// runs immediately. That gives you non-blocking sends and receives:
//
//	select {
//	case ch <- v:      // sent
//	default:           // channel full: drop, count, or report busy
//	}
//
// etcd's raft does this when a proposal cannot be accepted right now:
// instead of blocking the caller forever it returns ErrProposalDropped.
// Metrics and log pipelines do it to shed load instead of stalling the
// hot path. Dropping on purpose is a design decision; make it visible.
package main

import (
	"errors"
	"fmt"
)

var ErrDropped = errors.New("proposal dropped: queue full")

type proposer struct {
	q       chan string
	dropped int
}

func (p *proposer) Propose(cmd string) error {
	select {
	case p.q <- cmd:
		return nil
	«default:¦???»
		p.dropped++
		return ErrDropped
	}
}

// TryRecv returns the next item without waiting.
func (p *proposer) TryRecv() (string, bool) {
	select {
	case v := <-p.q:
		return v, true
	default:
		return "", «false¦???»
	}
}

func main() {
	p := &proposer{q: make(chan string, 2)}
	for _, c := range []string{"set a 1", "set b 2", "set c 3", "set d 4"} {
		fmt.Println(c, "->", p.Propose(c))
	}
	fmt.Println("dropped:", p.dropped)
	for {
		v, ok := p.TryRecv()
		if !ok {
			break
		}
		fmt.Println("drained", v)
	}
}
