// [raft] Step 12: delivering committed entries over applyCh.
//
// In MIT 6.5840 (and in etcd, via Ready().CommittedEntries) Raft does not
// call the state machine directly. It SENDS committed entries on a channel
// and the service on top (our KV store) receives and applies them:
//
//	type ApplyMsg struct { CommandValid bool; Command any; CommandIndex int }
//
// This decouples Raft from the application: Raft never waits on KV code
// while holding its own lock (remember exercise 075).
// Ownership rule: Raft owns applyCh, so Raft closes it on shutdown, and
// the KV loop ends naturally with `for msg := range applyCh`.
package main

import (
	"fmt"
	"strings"
)

type ApplyMsg struct {
	CommandValid bool
	Command      string
	CommandIndex int
}

type raft struct {
	log     []string // index 0 dummy
	applyCh chan ApplyMsg
}

// commitUpTo sends every entry up to commit, in order, then closes applyCh
// to say "no more entries" (we only do one round in this exercise).
func (r *raft) commitUpTo(commit int) {
	for i := 1; i <= commit; i++ {
		r.applyCh <- ApplyMsg{CommandValid: true, Command: r.log[i], CommandIndex: i}
	}
	«close(r.applyCh)¦// ???»
}

type kv struct {
	data map[string]string
	done chan struct{}
}

func (s *kv) run(applyCh «<-chan ApplyMsg¦???») {
	defer close(s.done)
	for msg := range applyCh {
		if !msg.CommandValid {
			continue
		}
		f := strings.Fields(msg.Command)
		switch f[0] {
		case "set":
			s.data[f[1]] = f[2]
		case "del":
			delete(s.data, f[1])
		}
		fmt.Printf("applied #%d %s\n", msg.CommandIndex, msg.Command)
	}
}

func main() {
	r := &raft{log: []string{"", "set a 1", "set b 2", "del a", "set c 3", "set d 4"}, applyCh: make(chan ApplyMsg)}
	s := &kv{data: map[string]string{}, done: make(chan struct{})}
	go s.run(r.applyCh)
	go r.commitUpTo(4) // entry 5 is not committed yet, it must not be applied
	«<-s.done¦???»
	fmt.Println(s.data)
}
