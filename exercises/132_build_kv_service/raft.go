package raft

import (
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

const (
	heartbeatInterval = 50 * time.Millisecond
	electionMin       = 200 * time.Millisecond
	electionJitter    = 200 * time.Millisecond
)

// Raft is one server.
type Raft struct {
	mu        sync.Mutex
	me        int
	n         int
	net       *Network
	persister *Persister
	applyCh   chan ApplyMsg
	applyCond *sync.Cond
	dead      atomic.Bool

	role        Role
	currentTerm int
	votedFor    int
	log         []Entry

	commitIndex int
	lastApplied int
	nextIndex   []int
	matchIndex  []int

	electionDeadline time.Time
	peers            []*Raft // filled by the harness: peers[i] is server i
}

// Make creates server me of n, restoring any state saved in persister.
func Make(n, me int, net *Network, persister *Persister, applyCh chan ApplyMsg) *Raft {
	rf := &Raft{me: me, n: n, net: net, persister: persister, applyCh: applyCh,
		votedFor: -1, log: []Entry{{Term: 0}}}
	rf.applyCond = sync.NewCond(&rf.mu)
	rf.readPersist(persister.ReadRaftState())
	rf.resetElectionTimer()
	go rf.ticker()
	go rf.applier()
	return rf
}

// SetPeers gives the server handles to every server (including itself).
func (rf *Raft) SetPeers(peers []*Raft) { rf.mu.Lock(); rf.peers = peers; rf.mu.Unlock() }

// GetState returns the current term and whether this server thinks it is leader.
func (rf *Raft) GetState() (int, bool) {
	rf.mu.Lock()
	defer rf.mu.Unlock()
	return rf.currentTerm, rf.role == Leader
}

// Kill stops the server's goroutines. A killed server never comes back;
// the harness makes a new one with the same persister.
func (rf *Raft) Kill() {
	rf.dead.Store(true)
	rf.mu.Lock()
	rf.applyCond.Broadcast()
	rf.mu.Unlock()
}

func (rf *Raft) killed() bool { return rf.dead.Load() }

func (rf *Raft) resetElectionTimer() {
	rf.electionDeadline = time.Now().Add(electionMin + time.Duration(rand.Int63n(int64(electionJitter))))
}

func (rf *Raft) ticker() {
	lastBeat := time.Time{}
	for !rf.killed() {
		rf.mu.Lock()
		switch {
		case rf.role == Leader && time.Since(lastBeat) >= heartbeatInterval:
			lastBeat = time.Now()
			rf.broadcastAppendEntries()
		case rf.role != Leader && time.Now().After(rf.electionDeadline):
			rf.startElection()
		}
		rf.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
}

func (rf *Raft) applier() {
	rf.mu.Lock()
	defer rf.mu.Unlock()
	for !rf.killed() {
		if rf.lastApplied >= rf.commitIndex {
			rf.applyCond.Wait()
			continue
		}
		rf.lastApplied++
		msg := ApplyMsg{Command: rf.log[rf.lastApplied].Command, CommandIndex: rf.lastApplied, CommandTerm: rf.log[rf.lastApplied].Term}
		rf.mu.Unlock()
		rf.applyCh <- msg // never send while holding the lock
		rf.mu.Lock()
	}
}

func (rf *Raft) sendRequestVote(to int, args *RequestVoteArgs, reply *RequestVoteReply) bool {
	p := rf.peers[to]
	return rf.net.Call(rf.me, to, func() { p.RequestVote(args, reply) })
}

func (rf *Raft) sendAppendEntries(to int, args *AppendEntriesArgs, reply *AppendEntriesReply) bool {
	p := rf.peers[to]
	return rf.net.Call(rf.me, to, func() { p.AppendEntries(args, reply) })
}
