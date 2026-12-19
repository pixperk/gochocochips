// [raft] Step 6: the state machine.
//
// Raft only agrees on a LOG. What the log means is up to a state
// machine that applies committed entries in order. hashicorp/raft (used
// by Consul, Nomad, Vault) calls it an FSM:
//
//	type FSM interface {
//	    Apply(*Log) interface{}
//	    Snapshot() (FSMSnapshot, error)
//	    Restore(io.ReadCloser) error
//	}
//
// Ours is simpler. The golden rule: Apply must be DETERMINISTIC. Every
// server applies the same entries in the same order and must end up in
// the same state. No clocks, no randomness, no map iteration order.
//
// chocodb commands are text: "set k v", "del k", "incr k".
package main

import (
	"fmt"
	"strconv"
	"strings"
)

type StateMachine interface {
	Apply(index int, cmd string) string
}

type KV struct {
	data        map[string]string
	lastApplied int
}

// NewKV returns a ready-to-use KV store.
func NewKV() *KV { return &KV{data: map[string]string{}} }

// Apply executes one committed command and returns the result for the client.
func (kv *KV) Apply(index int, cmd string) string {
	if index <= kv.lastApplied {
		return "dup" // never apply the same entry twice
	}
	kv.lastApplied = index
	f := strings.Fields(cmd)
	switch {
	case len(f) == 3 && f[0] == "set":
		kv.data[f[1]] = f[2]
		return "OK"
	case len(f) == 2 && f[0] == "del":
		«delete(kv.data, f[1])¦???»
		return "OK"
	case len(f) == 2 && f[0] == "incr":
		n, _ := strconv.Atoi(kv.data[f[1]])
		n++
		kv.data[f[1]] = strconv.Itoa(n)
		return «kv.data[f[1]]¦???»
	}
	return "ERR unknown command"
}

var _ StateMachine = «(*KV)(nil)¦???»

type entry struct {
	index int
	cmd   string
}

func main() {
	committed := []entry{{1, "set a 1"}, {2, "incr hits"}, {3, "incr hits"}, {3, "incr hits"}, {4, "del a"}, {5, "flip table"}}
	var sm StateMachine = NewKV()
	for _, e := range committed {
		fmt.Printf("%d %-12s => %s\n", e.index, e.cmd, sm.Apply(e.index, e.cmd))
	}
	kv := sm.(*KV)
	fmt.Println(kv.data, kv.lastApplied)
}
