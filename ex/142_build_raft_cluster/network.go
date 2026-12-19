package raft

// This file is GIVEN. It simulates a network between Raft servers that can
// be cut, healed, and made unreliable (dropped and delayed messages).
// You do not need to change it.

import (
	"math/rand"
	"sync"
	"time"
)

// Network connects servers by id. Calls are synchronous function calls
// with simulated delay, loss and partitions.
type Network struct {
	mu       sync.Mutex
	enabled  map[int]bool
	reliable bool
	rng      *rand.Rand
	rpcs     int
}

// NewNetwork returns a reliable network with no servers connected.
func NewNetwork() *Network {
	return &Network{enabled: map[int]bool{}, reliable: true, rng: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

// Connect lets server id send and receive.
func (n *Network) Connect(id int) { n.mu.Lock(); n.enabled[id] = true; n.mu.Unlock() }

// Disconnect cuts server id off. In-flight calls to or from it fail.
func (n *Network) Disconnect(id int) { n.mu.Lock(); n.enabled[id] = false; n.mu.Unlock() }

// SetReliable turns message loss and long delays off (true) or on (false).
func (n *Network) SetReliable(r bool) { n.mu.Lock(); n.reliable = r; n.mu.Unlock() }

// RPCCount reports how many calls were attempted.
func (n *Network) RPCCount() int { n.mu.Lock(); defer n.mu.Unlock(); return n.rpcs }

func (n *Network) ok(ids ...int) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, id := range ids {
		if id >= 0 && !n.enabled[id] {
			return false
		}
	}
	return true
}

// Call delivers fn from one server to another. It returns false if the
// request or the reply was lost. Use from = -1 for clients outside the cluster.
func (n *Network) Call(from, to int, fn func()) bool {
	n.mu.Lock()
	n.rpcs++
	reliable := n.reliable
	var delay time.Duration
	drop := false
	if reliable {
		delay = time.Duration(n.rng.Intn(2)) * time.Millisecond
	} else {
		delay = time.Duration(n.rng.Intn(27)) * time.Millisecond
		drop = n.rng.Intn(10) == 0
	}
	n.mu.Unlock()

	if !n.ok(from, to) {
		time.Sleep(delay + 10*time.Millisecond) // a dead link looks like a timeout
		return false
	}
	time.Sleep(delay)
	if drop {
		return false
	}
	fn()
	if !reliable && n.rngDrop() {
		return false // reply lost
	}
	return n.ok(from, to)
}

func (n *Network) rngDrop() bool { n.mu.Lock(); defer n.mu.Unlock(); return n.rng.Intn(10) == 0 }
