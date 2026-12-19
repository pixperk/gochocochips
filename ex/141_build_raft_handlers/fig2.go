«package fig2

// Role of a server.
type Role int

const (
	Follower Role = iota
	Candidate
	Leader
)

// Entry is a log entry.
type Entry struct {
	Term    int
	Command string
}

// State is the persistent and volatile state a handler needs.
type State struct {
	CurrentTerm int
	VotedFor    int
	Log         []Entry
	CommitIndex int
	Role        Role
}

// NewState returns a fresh follower.
func NewState() *State { return &State{VotedFor: -1, Log: []Entry{{Term: 0}}} }

type RequestVoteArgs struct{ Term, CandidateID, LastLogIndex, LastLogTerm int }
type RequestVoteReply struct {
	Term        int
	VoteGranted bool
}

type AppendEntriesArgs struct {
	Term, LeaderID, PrevLogIndex, PrevLogTerm int
	Entries                                   []Entry
	LeaderCommit                              int
}
type AppendEntriesReply struct {
	Term          int
	Success       bool
	ConflictIndex int
}

func (s *State) lastIndex() int { return len(s.Log) - 1 }
func (s *State) lastTerm() int  { return s.Log[len(s.Log)-1].Term }

func (s *State) observe(term int) {
	if term > s.CurrentTerm {
		s.CurrentTerm, s.VotedFor, s.Role = term, -1, Follower
	}
}

// HandleRequestVote implements the RequestVote receiver rules.
func (s *State) HandleRequestVote(a RequestVoteArgs) RequestVoteReply {
	s.observe(a.Term)
	r := RequestVoteReply{Term: s.CurrentTerm}
	if a.Term < s.CurrentTerm {
		return r
	}
	upToDate := a.LastLogTerm > s.lastTerm() || (a.LastLogTerm == s.lastTerm() && a.LastLogIndex >= s.lastIndex())
	if (s.VotedFor == -1 || s.VotedFor == a.CandidateID) && upToDate {
		s.VotedFor = a.CandidateID
		r.VoteGranted = true
	}
	return r
}

// HandleAppendEntries implements the AppendEntries receiver rules.
func (s *State) HandleAppendEntries(a AppendEntriesArgs) AppendEntriesReply {
	s.observe(a.Term)
	r := AppendEntriesReply{Term: s.CurrentTerm}
	if a.Term < s.CurrentTerm {
		return r
	}
	s.Role = Follower
	if a.PrevLogIndex > s.lastIndex() {
		r.ConflictIndex = s.lastIndex() + 1
		return r
	}
	if t := s.Log[a.PrevLogIndex].Term; t != a.PrevLogTerm {
		i := a.PrevLogIndex
		for i > 1 && s.Log[i-1].Term == t {
			i--
		}
		r.ConflictIndex = i
		return r
	}
	for i, e := range a.Entries {
		idx := a.PrevLogIndex + 1 + i
		if idx <= s.lastIndex() {
			if s.Log[idx].Term == e.Term {
				continue
			}
			s.Log = s.Log[:idx]
		}
		s.Log = append(s.Log, a.Entries[i:]...)
		break
	}
	r.Success = true
	if a.LeaderCommit > s.CommitIndex {
		s.CommitIndex = min(a.LeaderCommit, a.PrevLogIndex+len(a.Entries))
	}
	return r
}
¦package fig2

// Read README.md, then build the receiver rules here.
»
