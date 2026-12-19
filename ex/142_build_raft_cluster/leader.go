«package raft

// startElection: caller holds rf.mu.
func (rf *Raft) startElection() {
	rf.role = Candidate
	rf.currentTerm++
	rf.votedFor = rf.me
	rf.persist()
	rf.resetElectionTimer()
	term := rf.currentTerm
	args := &RequestVoteArgs{Term: term, CandidateID: rf.me, LastLogIndex: rf.lastIndex(), LastLogTerm: rf.lastTerm()}
	votes := 1
	for peer := range rf.n {
		if peer == rf.me {
			continue
		}
		go func() {
			var reply RequestVoteReply
			if !rf.sendRequestVote(peer, args, &reply) {
				return
			}
			rf.mu.Lock()
			defer rf.mu.Unlock()
			if reply.Term > rf.currentTerm {
				rf.stepDown(reply.Term)
				return
			}
			if rf.role != Candidate || rf.currentTerm != term || !reply.VoteGranted {
				return
			}
			votes++
			if votes > rf.n/2 {
				rf.becomeLeader()
			}
		}()
	}
}

// becomeLeader: caller holds rf.mu.
func (rf *Raft) becomeLeader() {
	rf.role = Leader
	rf.nextIndex = make([]int, rf.n)
	rf.matchIndex = make([]int, rf.n)
	for i := range rf.n {
		rf.nextIndex[i] = rf.lastIndex() + 1
	}
	rf.matchIndex[rf.me] = rf.lastIndex()
	rf.broadcastAppendEntries()
}

// broadcastAppendEntries: caller holds rf.mu.
func (rf *Raft) broadcastAppendEntries() {
	for peer := range rf.n {
		if peer != rf.me {
			rf.replicateTo(peer)
		}
	}
}

// replicateTo sends one AppendEntries to peer. Caller holds rf.mu.
func (rf *Raft) replicateTo(peer int) {
	prev := rf.nextIndex[peer] - 1
	args := &AppendEntriesArgs{
		Term: rf.currentTerm, LeaderID: rf.me,
		PrevLogIndex: prev, PrevLogTerm: rf.log[prev].Term,
		Entries:      append([]Entry(nil), rf.log[prev+1:]...),
		LeaderCommit: rf.commitIndex,
	}
	go func() {
		var reply AppendEntriesReply
		if !rf.sendAppendEntries(peer, args, &reply) {
			return
		}
		rf.mu.Lock()
		defer rf.mu.Unlock()
		if reply.Term > rf.currentTerm {
			rf.stepDown(reply.Term)
			return
		}
		if rf.role != Leader || rf.currentTerm != args.Term {
			return // stale reply from an old term
		}
		if reply.Success {
			match := args.PrevLogIndex + len(args.Entries)
			rf.matchIndex[peer] = max(rf.matchIndex[peer], match)
			rf.nextIndex[peer] = max(rf.nextIndex[peer], match+1)
			rf.advanceCommitIndex()
			return
		}
		if reply.ConflictIndex > 0 {
			rf.nextIndex[peer] = max(1, min(reply.ConflictIndex, rf.lastIndex()+1))
		}
	}()
}

// advanceCommitIndex: caller holds rf.mu. Only entries from the current term
// are committed by counting replicas (Figure 8).
func (rf *Raft) advanceCommitIndex() {
	for n := rf.lastIndex(); n > rf.commitIndex; n-- {
		if rf.log[n].Term != rf.currentTerm {
			break
		}
		count := 0
		for i := range rf.n {
			if i == rf.me || rf.matchIndex[i] >= n {
				count++
			}
		}
		if count > rf.n/2 {
			rf.commitIndex = n
			rf.applyCond.Broadcast()
			return
		}
	}
}

// Start proposes command. Returns its index, the term, and whether this
// server is the leader. It returns immediately; commitment shows up on applyCh.
func (rf *Raft) Start(command any) (int, int, bool) {
	rf.mu.Lock()
	defer rf.mu.Unlock()
	if rf.role != Leader || rf.killed() {
		return -1, rf.currentTerm, false
	}
	rf.log = append(rf.log, Entry{Term: rf.currentTerm, Command: command})
	rf.persist()
	rf.matchIndex[rf.me] = rf.lastIndex()
	rf.broadcastAppendEntries()
	return rf.lastIndex(), rf.currentTerm, true
}
¦package raft

// Read README.md. These are the functions you implement. The rest of the
// server (ticker, handlers, applier, network) is in the other files.

// startElection becomes a candidate and asks every peer for a vote.
// Called by ticker() with rf.mu held.
func (rf *Raft) startElection() {
	// TODO: README step 1
}

// becomeLeader initialises leader state. Called with rf.mu held.
func (rf *Raft) becomeLeader() {
	// TODO: README step 2
}

// broadcastAppendEntries sends AppendEntries to every peer. Called with rf.mu held.
func (rf *Raft) broadcastAppendEntries() {
	// TODO: README step 3
}

// replicateTo sends one AppendEntries to peer and handles the reply. Called with rf.mu held.
func (rf *Raft) replicateTo(peer int) {
	// TODO: README step 3
}

// advanceCommitIndex moves commitIndex forward when a majority has an entry. Called with rf.mu held.
func (rf *Raft) advanceCommitIndex() {
	// TODO: README step 4
}

// Start proposes command. Returns its index, the current term, and whether
// this server is the leader.
func (rf *Raft) Start(command any) (int, int, bool) {
	// TODO: README step 5
	return -1, 0, false
}
»