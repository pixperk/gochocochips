package raft

// Entry is one log entry. Index 0 of the log is a dummy with term 0.
type Entry struct {
	Term    int
	Command any
}

// RequestVoteArgs is sent by candidates (Raft paper, Figure 2).
type RequestVoteArgs struct {
	Term         int
	CandidateID  int
	LastLogIndex int
	LastLogTerm  int
}

// RequestVoteReply answers a RequestVote.
type RequestVoteReply struct {
	Term        int
	VoteGranted bool
}

// AppendEntriesArgs is sent by leaders to replicate entries and as heartbeat.
type AppendEntriesArgs struct {
	Term         int
	LeaderID     int
	PrevLogIndex int
	PrevLogTerm  int
	Entries      []Entry
	LeaderCommit int
}

// AppendEntriesReply answers an AppendEntries. ConflictIndex lets the leader
// skip back quickly: the follower suggests where nextIndex should go.
type AppendEntriesReply struct {
	Term          int
	Success       bool
	ConflictIndex int
}

// ApplyMsg is delivered on applyCh for every committed entry, in order.
type ApplyMsg struct {
	Command      any
	CommandIndex int
	CommandTerm  int
}

// Role of a server.
type Role int

const (
	Follower Role = iota
	Candidate
	Leader
)
