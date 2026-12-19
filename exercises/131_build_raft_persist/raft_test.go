package raft

import (
	"math/rand"
	"testing"
	"time"
)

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

func TestPersistRestartAll(t *testing.T) {
	c := newCluster(t, 3, true)
	c.one(11, 3, true)
	for i := range 3 {
		c.restart(i)
	}
	for i := range 3 {
		c.connect(i)
	}
	c.one(12, 3, true)
	leader := c.checkOneLeader()
	c.restart(leader)
	c.connect(leader)
	c.one(13, 3, true)
	leader2 := c.checkOneLeader()
	c.disconnect(leader2)
	c.one(14, 2, true)
	c.restart(leader2)
	c.connect(leader2)
	c.wait(4, 3, -1) // the restarted server must catch up
}

func TestPersistLeaderCrashes(t *testing.T) {
	c := newCluster(t, 5, true)
	index := 1
	for iters := range 6 {
		c.one(10+index, 5, true)
		index++
		leader := c.checkOneLeader()
		c.crash(leader)
		c.crash((leader + 1) % 5)
		c.one(10+index, 3, true)
		index++
		c.restart(leader)
		c.connect(leader)
		c.restart((leader + 1) % 5)
		c.connect((leader + 1) % 5)
		_ = iters
	}
	c.one(1000, 5, true)
}

func TestFigure8Unreliable(t *testing.T) {
	c := newCluster(t, 5, false)
	c.one(rand.Intn(10000), 1, true)
	nup := 5
	for iters := range 300 {
		if iters == 200 {
			c.net.SetReliable(true)
		}
		leader := -1
		for i := range 5 {
			if c.connected[i] {
				if _, _, ok := c.rafts[i].Start(rand.Intn(10000)); ok {
					leader = i
				}
			}
		}
		if rand.Intn(1000) < 100 {
			time.Sleep(time.Duration(rand.Intn(int(electionMin.Milliseconds()/2))) * time.Millisecond)
		} else {
			time.Sleep(time.Duration(rand.Intn(13)) * time.Millisecond)
		}
		if leader != -1 && rand.Intn(1000) < int(electionMin.Milliseconds())/2 {
			c.disconnect(leader)
			nup--
		}
		if nup < 3 {
			if s := rand.Intn(5); !c.connected[s] {
				c.connect(s)
				nup++
			}
		}
	}
	for i := range 5 {
		c.connect(i)
	}
	c.one(rand.Intn(10000), 5, true)
}

func TestPersistRoundTrip(t *testing.T) {
	p := NewPersister()
	rf := &Raft{persister: p, currentTerm: 7, votedFor: 2, log: []Entry{{Term: 0}, {Term: 3, Command: "set a 1"}, {Term: 7, Command: 42}}}
	rf.persist()
	if p.RaftStateSize() == 0 {
		t.Fatal("persist() saved nothing")
	}
	got := &Raft{votedFor: -1, log: []Entry{{Term: 0}}}
	got.readPersist(p.ReadRaftState())
	if got.currentTerm != 7 || got.votedFor != 2 || len(got.log) != 3 || got.log[1].Command != "set a 1" || got.log[2].Command != 42 {
		t.Fatalf("restored term=%d votedFor=%d log=%v", got.currentTerm, got.votedFor, got.log)
	}
	fresh := &Raft{votedFor: -1, log: []Entry{{Term: 0}}}
	fresh.readPersist(nil)
	if fresh.currentTerm != 0 || fresh.votedFor != -1 || len(fresh.log) != 1 {
		t.Fatal("readPersist of empty data must leave the fresh state alone")
	}
}
