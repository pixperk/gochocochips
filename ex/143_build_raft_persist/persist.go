«package raft

// The Persister is GIVEN. You implement persist and readPersist below.

import (
	"bytes"
	"encoding/gob"
	"sync"
)

// Persister is GIVEN. It stands in for a disk.
type Persister struct {
	mu    sync.Mutex
	state []byte
}

func NewPersister() *Persister { return &Persister{} }

// Copy returns an independent persister with the same contents (used on crash).
func (p *Persister) Copy() *Persister {
	p.mu.Lock()
	defer p.mu.Unlock()
	return &Persister{state: append([]byte(nil), p.state...)}
}

func (p *Persister) Save(state []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.state = append([]byte(nil), state...)
}

func (p *Persister) ReadRaftState() []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]byte(nil), p.state...)
}

func (p *Persister) RaftStateSize() int { p.mu.Lock(); defer p.mu.Unlock(); return len(p.state) }

// persist saves currentTerm, votedFor and log. Caller holds rf.mu.
func (rf *Raft) persist() {
	var buf bytes.Buffer
	e := gob.NewEncoder(&buf)
	if err := e.Encode(rf.currentTerm); err != nil {
		panic(err)
	}
	e.Encode(rf.votedFor)
	e.Encode(rf.log)
	rf.persister.Save(buf.Bytes())
}

// readPersist restores state saved by persist.
func (rf *Raft) readPersist(data []byte) {
	if len(data) == 0 {
		return
	}
	d := gob.NewDecoder(bytes.NewReader(data))
	var term, voted int
	var log []Entry
	if d.Decode(&term) != nil || d.Decode(&voted) != nil || d.Decode(&log) != nil {
		panic("readPersist: corrupt state")
	}
	rf.currentTerm, rf.votedFor, rf.log = term, voted, log
}
¦package raft

// The Persister is GIVEN. You implement persist and readPersist below.

import (
	"bytes"
	"encoding/gob"
	"sync"
)

// Persister is GIVEN. It stands in for a disk.
type Persister struct {
	mu    sync.Mutex
	state []byte
}

func NewPersister() *Persister { return &Persister{} }

// Copy returns an independent persister with the same contents (used on crash).
func (p *Persister) Copy() *Persister {
	p.mu.Lock()
	defer p.mu.Unlock()
	return &Persister{state: append([]byte(nil), p.state...)}
}

func (p *Persister) Save(state []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.state = append([]byte(nil), state...)
}

func (p *Persister) ReadRaftState() []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]byte(nil), p.state...)
}

func (p *Persister) RaftStateSize() int { p.mu.Lock(); defer p.mu.Unlock(); return len(p.state) }

// persist saves currentTerm, votedFor and log. Caller holds rf.mu.
func (rf *Raft) persist() {
	// TODO: README step 1
}

// readPersist restores state saved by persist.
func (rf *Raft) readPersist(data []byte) {
	// TODO: README step 2
}
»