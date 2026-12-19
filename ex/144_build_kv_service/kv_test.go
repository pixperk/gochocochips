package raft

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

type kvCluster struct {
	t          *testing.T
	mu         sync.Mutex
	n          int
	net        *Network
	rafts      []*Raft
	kvs        []*KVServer
	persisters []*Persister
}

func newKVCluster(t *testing.T, n int, reliable bool) *kvCluster {
	c := &kvCluster{t: t, n: n, net: NewNetwork(), rafts: make([]*Raft, n), kvs: make([]*KVServer, n), persisters: make([]*Persister, n)}
	c.net.SetReliable(reliable)
	for i := range n {
		c.persisters[i] = NewPersister()
		c.start(i)
		c.net.Connect(i)
	}
	t.Cleanup(func() {
		for i := range n {
			c.server(i).Kill()
			c.mu.Lock()
			c.rafts[i].Kill()
			c.mu.Unlock()
		}
	})
	return c
}

func (c *kvCluster) start(i int) {
	ch := make(chan ApplyMsg)
	rf := Make(c.n, i, c.net, c.persisters[i], ch)
	kv := StartKVServer(rf, ch)
	c.mu.Lock()
	c.rafts[i], c.kvs[i] = rf, kv
	peers := append([]*Raft(nil), c.rafts...)
	c.mu.Unlock()
	for _, r := range peers {
		if r != nil {
			r.SetPeers(peers)
		}
	}
}

func (c *kvCluster) server(i int) *KVServer { c.mu.Lock(); defer c.mu.Unlock(); return c.kvs[i] }

func (c *kvCluster) restart(i int) {
	c.net.Disconnect(i)
	c.mu.Lock()
	c.kvs[i].Kill()
	c.rafts[i].Kill()
	c.persisters[i] = c.persisters[i].Copy()
	c.mu.Unlock()
	c.start(i)
	c.net.Connect(i)
}

func (c *kvCluster) clerk() *Clerk { return MakeClerk(c.net, c.n, c.server) }

func (c *kvCluster) leader() int {
	for range 50 {
		for i := range c.n {
			c.mu.Lock()
			rf := c.rafts[i]
			c.mu.Unlock()
			if _, l := rf.GetState(); l {
				return i
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	c.t.Fatal("no leader")
	return -1
}

// checkAppends verifies every client's appends appear exactly once and in order.
func checkAppends(t *testing.T, v string, clients, counts int) {
	t.Helper()
	for cl := range clients {
		last := -1
		for j := range counts {
			tok := fmt.Sprintf("x %d %d y", cl, j)
			off := strings.Index(v, tok)
			if off < 0 {
				t.Fatalf("missing append %q", tok)
			}
			if strings.LastIndex(v, tok) != off {
				t.Fatalf("duplicate append %q (a retried request was applied twice)", tok)
			}
			if off <= last {
				t.Fatalf("append %q out of order", tok)
			}
			last = off
		}
	}
}

func runClients(c *kvCluster, clients, counts int, key string) {
	var wg sync.WaitGroup
	for cl := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ck := c.clerk()
			for j := range counts {
				ck.Append(key, fmt.Sprintf("x %d %d y", cl, j))
			}
		}()
	}
	wg.Wait()
}

func TestKVBasic(t *testing.T) {
	c := newKVCluster(t, 3, true)
	ck := c.clerk()
	if v := ck.Get("missing"); v != "" {
		t.Fatalf("Get(missing) = %q, want empty", v)
	}
	ck.Put("a", "choco")
	ck.Append("a", "late")
	if v := ck.Get("a"); v != "chocolate" {
		t.Fatalf("Get(a) = %q, want chocolate", v)
	}
	if v := c.clerk().Get("a"); v != "chocolate" {
		t.Fatal("a second client must see the same value")
	}
}

func TestKVConcurrentClients(t *testing.T) {
	c := newKVCluster(t, 3, true)
	runClients(c, 5, 10, "k")
	checkAppends(t, c.clerk().Get("k"), 5, 10)
}

func TestKVLeaderFailures(t *testing.T) {
	c := newKVCluster(t, 5, true)
	done := make(chan struct{})
	go func() {
		defer close(done)
		runClients(c, 3, 15, "k")
	}()
	for range 3 {
		time.Sleep(400 * time.Millisecond)
		l := c.leader()
		c.net.Disconnect(l)
		time.Sleep(600 * time.Millisecond)
		c.net.Connect(l)
	}
	<-done
	checkAppends(t, c.clerk().Get("k"), 3, 15)
}

func TestKVUnreliableNoDuplicates(t *testing.T) {
	c := newKVCluster(t, 5, false)
	runClients(c, 3, 10, "k")
	c.net.SetReliable(true)
	checkAppends(t, c.clerk().Get("k"), 3, 10)
}

func TestKVRestartAll(t *testing.T) {
	c := newKVCluster(t, 3, true)
	ck := c.clerk()
	ck.Put("a", "1")
	ck.Append("a", "2")
	for i := range 3 {
		c.restart(i)
	}
	if v := ck.Get("a"); v != "12" {
		t.Fatalf("after restarting every server Get(a) = %q, want 12", v)
	}
	ck.Append("a", "3")
	if v := c.clerk().Get("a"); v != "123" {
		t.Fatalf("Get(a) = %q, want 123", v)
	}
}
