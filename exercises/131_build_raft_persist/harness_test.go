package raft

// Test harness, in the spirit of the MIT 6.5840 labs' config.go.

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"
)

type cluster struct {
	t          *testing.T
	mu         sync.Mutex
	n          int
	net        *Network
	rafts      []*Raft
	persisters []*Persister
	connected  []bool
	applied    []map[int]any // per server: index -> command
	maxIndex   int
	errMsg     string
}

func newCluster(t *testing.T, n int, reliable bool) *cluster {
	c := &cluster{t: t, n: n, net: NewNetwork(), rafts: make([]*Raft, n), persisters: make([]*Persister, n),
		connected: make([]bool, n), applied: make([]map[int]any, n)}
	c.net.SetReliable(reliable)
	for i := range n {
		c.persisters[i] = NewPersister()
		c.start(i)
	}
	c.wirePeers()
	for i := range n {
		c.connect(i)
	}
	t.Cleanup(c.cleanup)
	return c
}

func (c *cluster) wirePeers() {
	for i := range c.n {
		if c.rafts[i] != nil {
			c.rafts[i].SetPeers(c.rafts)
		}
	}
}

func (c *cluster) start(i int) {
	c.mu.Lock()
	c.applied[i] = map[int]any{}
	c.mu.Unlock()
	ch := make(chan ApplyMsg)
	rf := Make(c.n, i, c.net, c.persisters[i], ch)
	c.mu.Lock()
	c.rafts[i] = rf
	c.mu.Unlock()
	go c.collect(i, rf, ch)
}

func (c *cluster) collect(i int, rf *Raft, ch chan ApplyMsg) {
	for msg := range ch {
		c.mu.Lock()
		for j := range c.n {
			if old, ok := c.applied[j][msg.CommandIndex]; ok && old != msg.Command {
				c.errMsg = fmt.Sprintf("commit index=%d server=%d %v != server=%d %v", msg.CommandIndex, i, msg.Command, j, old)
			}
		}
		if _, prev := c.applied[i][msg.CommandIndex-1]; msg.CommandIndex > 1 && !prev {
			c.errMsg = fmt.Sprintf("server %d applied %d out of order", i, msg.CommandIndex)
		}
		c.applied[i][msg.CommandIndex] = msg.Command
		c.maxIndex = max(c.maxIndex, msg.CommandIndex)
		c.mu.Unlock()
	}
}

func (c *cluster) crash(i int) {
	c.disconnect(i)
	c.mu.Lock()
	rf := c.rafts[i]
	c.mu.Unlock()
	if rf != nil {
		rf.Kill()
	}
	c.mu.Lock()
	c.persisters[i] = c.persisters[i].Copy() // later writes by the dead server must not count
	c.mu.Unlock()
}

func (c *cluster) restart(i int) {
	c.crash(i)
	c.start(i)
	c.wirePeers()
}

func (c *cluster) connect(i int)    { c.connected[i] = true; c.net.Connect(i) }
func (c *cluster) disconnect(i int) { c.connected[i] = false; c.net.Disconnect(i) }

func (c *cluster) cleanup() {
	for _, rf := range c.rafts {
		if rf != nil {
			rf.Kill()
		}
	}
}

func (c *cluster) checkErr() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.errMsg != "" {
		c.t.Fatal(c.errMsg)
	}
}

func (c *cluster) checkOneLeader() int {
	c.t.Helper()
	for range 10 {
		time.Sleep(time.Duration(450+rand.Intn(100)) * time.Millisecond)
		leaders := map[int][]int{}
		for i := range c.n {
			if c.connected[i] {
				if term, lead := c.rafts[i].GetState(); lead {
					leaders[term] = append(leaders[term], i)
				}
			}
		}
		last := -1
		for term, ls := range leaders {
			if len(ls) > 1 {
				c.t.Fatalf("term %d has %d leaders: %v", term, len(ls), ls)
			}
			last = max(last, term)
		}
		if last >= 0 {
			return leaders[last][0]
		}
	}
	c.t.Fatal("expected one leader, got none")
	return -1
}

func (c *cluster) checkTerms() int {
	c.t.Helper()
	term := -1
	for i := range c.n {
		if c.connected[i] {
			t, _ := c.rafts[i].GetState()
			if term == -1 {
				term = t
			} else if term != t {
				c.t.Fatalf("servers disagree on term: %d vs %d", term, t)
			}
		}
	}
	return term
}

func (c *cluster) checkNoLeader() {
	c.t.Helper()
	for i := range c.n {
		if c.connected[i] {
			if _, lead := c.rafts[i].GetState(); lead {
				c.t.Fatalf("server %d claims to be leader without a majority", i)
			}
		}
	}
}

// nCommitted returns how many servers have applied index, and the command.
func (c *cluster) nCommitted(index int) (int, any) {
	c.checkErr()
	c.mu.Lock()
	defer c.mu.Unlock()
	count := 0
	var cmd any
	for i := range c.n {
		if v, ok := c.applied[i][index]; ok {
			if count > 0 && v != cmd {
				c.t.Fatalf("committed values at index %d differ: %v vs %v", index, cmd, v)
			}
			count++
			cmd = v
		}
	}
	return count, cmd
}

// one submits cmd to whichever server is leader, retrying for up to 10s,
// and waits until at least expected servers applied it. It returns the index.
func (c *cluster) one(cmd any, expected int, retry bool) int {
	c.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	start := 0
	for time.Now().Before(deadline) {
		index := -1
		for range c.n {
			start = (start + 1) % c.n
			if !c.connected[start] {
				continue
			}
			c.mu.Lock()
			rf := c.rafts[start]
			c.mu.Unlock()
			if idx, _, ok := rf.Start(cmd); ok {
				index = idx
				break
			}
		}
		if index != -1 {
			t1 := time.Now()
			for time.Since(t1) < 2*time.Second {
				if nd, got := c.nCommitted(index); nd >= expected && got == cmd {
					return index
				}
				time.Sleep(20 * time.Millisecond)
			}
			if !retry {
				c.t.Fatalf("one(%v) failed to reach agreement", cmd)
			}
		} else {
			time.Sleep(50 * time.Millisecond)
		}
	}
	c.t.Fatalf("one(%v) failed to reach agreement within 10s", cmd)
	return -1
}

func (c *cluster) wait(index, n, startTerm int) any {
	c.t.Helper()
	to := 10 * time.Millisecond
	for range 30 {
		if nd, _ := c.nCommitted(index); nd >= n {
			break
		}
		time.Sleep(to)
		to = min(to*2, time.Second)
		if startTerm > -1 {
			for _, rf := range c.rafts {
				if t, _ := rf.GetState(); t > startTerm {
					return -1 // someone moved on, cannot guarantee commitment
				}
			}
		}
	}
	nd, cmd := c.nCommitted(index)
	if nd < n {
		c.t.Fatalf("only %d servers committed index %d, wanted %d", nd, index, n)
	}
	return cmd
}
