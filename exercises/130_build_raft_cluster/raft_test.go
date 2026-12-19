package raft

import (
	"math/rand"
	"sync"
	"testing"
	"time"
)

func TestInitialElection(t *testing.T) {
	c := newCluster(t, 3, true)
	c.checkOneLeader()
	time.Sleep(50 * time.Millisecond)
	t1 := c.checkTerms()
	if t1 < 1 {
		t.Fatalf("term is %d, should be at least 1 after an election", t1)
	}
	time.Sleep(2 * electionMin)
	if t2 := c.checkTerms(); t1 != t2 {
		t.Logf("warning: term changed without failures (%d -> %d)", t1, t2)
	}
	c.checkOneLeader()
}

func TestReElection(t *testing.T) {
	c := newCluster(t, 3, true)
	l1 := c.checkOneLeader()
	c.disconnect(l1)
	c.checkOneLeader()
	c.connect(l1) // old leader rejoins: must not disturb the new one
	l2 := c.checkOneLeader()
	c.disconnect(l2)
	c.disconnect((l2 + 1) % 3)
	time.Sleep(2 * time.Second)
	c.checkNoLeader()
	c.connect((l2 + 1) % 3)
	c.checkOneLeader()
	c.connect(l2)
	c.checkOneLeader()
}

func TestBasicAgree(t *testing.T) {
	c := newCluster(t, 3, true)
	for want := 1; want <= 3; want++ {
		if nd, _ := c.nCommitted(want); nd > 0 {
			t.Fatal("committed before Start()")
		}
		if got := c.one(want*100, 3, false); got != want {
			t.Fatalf("got index %d, want %d", got, want)
		}
	}
}

func TestFollowerFailure(t *testing.T) {
	c := newCluster(t, 3, true)
	c.one(101, 3, false)
	leader := c.checkOneLeader()
	c.disconnect((leader + 1) % 3)
	c.one(102, 2, false)
	time.Sleep(2 * electionMin)
	c.one(103, 2, false)
	leader2 := c.checkOneLeader()
	c.disconnect((leader2 + 1) % 3)
	c.disconnect((leader2 + 2) % 3)
	index, _, ok := c.rafts[leader2].Start(104)
	if !ok {
		t.Fatal("leader rejected Start()")
	}
	time.Sleep(2 * electionMin)
	if n, _ := c.nCommitted(index); n > 0 {
		t.Fatalf("%d committed without a majority", n)
	}
}

func TestRejoin(t *testing.T) {
	c := newCluster(t, 3, true)
	c.one(101, 3, true)
	l1 := c.checkOneLeader()
	c.disconnect(l1)
	// The old leader accepts entries nobody else will ever see.
	c.rafts[l1].Start(102)
	c.rafts[l1].Start(103)
	c.rafts[l1].Start(104)
	c.one(103, 2, true)
	l2 := c.checkOneLeader()
	c.disconnect(l2)
	c.connect(l1)
	c.one(104, 2, true)
	c.connect(l2)
	c.one(105, 3, true)
}

func TestBackup(t *testing.T) {
	c := newCluster(t, 5, true)
	c.one(rand.Int(), 5, true)
	leader1 := c.checkOneLeader()
	// Put the leader and one follower in a minority partition.
	c.disconnect((leader1 + 2) % 5)
	c.disconnect((leader1 + 3) % 5)
	c.disconnect((leader1 + 4) % 5)
	for range 30 {
		c.rafts[leader1].Start(rand.Int())
	}
	time.Sleep(electionMin)
	c.disconnect((leader1 + 0) % 5)
	c.disconnect((leader1 + 1) % 5)
	c.connect((leader1 + 2) % 5)
	c.connect((leader1 + 3) % 5)
	c.connect((leader1 + 4) % 5)
	for range 30 {
		c.one(rand.Int(), 3, true)
	}
	// Heal everything; the minority's entries must be overwritten.
	for i := range 5 {
		c.connect(i)
	}
	c.one(rand.Int(), 5, true)
}

func TestUnreliableAgree(t *testing.T) {
	c := newCluster(t, 5, false)
	var wg sync.WaitGroup
	for iters := 1; iters < 20; iters++ {
		for j := range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				c.one(100*iters+j, 1, true)
			}()
		}
		c.one(iters, 1, true)
	}
	c.net.SetReliable(true)
	wg.Wait()
	c.one(100, 5, true)
}
