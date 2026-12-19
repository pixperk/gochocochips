package raft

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
