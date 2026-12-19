package raft

// This file is GIVEN for exercise 130. Persistence is exercise 131.

import "sync"

// Persister stands in for a disk.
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

// persist does nothing yet. You will implement it in exercise 131.
func (rf *Raft) persist() {}

// readPersist does nothing yet. You will implement it in exercise 131.
func (rf *Raft) readPersist(data []byte) {}
