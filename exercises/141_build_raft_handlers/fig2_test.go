package fig2

import (
	"testing"
)

func withLog(term int, terms ...int) *State {
	s := NewState()
	s.CurrentTerm = term
	for i, t := range terms {
		s.Log = append(s.Log, Entry{Term: t, Command: string(rune('a' + i))})
	}
	return s
}

func logTerms(s *State) []int {
	var out []int
	for _, e := range s.Log[1:] {
		out = append(out, e.Term)
	}
	return out
}

func eq(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestNewState(t *testing.T) {
	s := NewState()
	if s.CurrentTerm != 0 || s.VotedFor != -1 || len(s.Log) != 1 || s.Log[0].Term != 0 || s.Role != Follower {
		t.Fatalf("NewState() = %+v", s)
	}
}

func TestRequestVote(t *testing.T) {
	t.Run("grants to up-to-date candidate", func(t *testing.T) {
		s := withLog(2, 1, 2)
		r := s.HandleRequestVote(RequestVoteArgs{Term: 3, CandidateID: 4, LastLogIndex: 2, LastLogTerm: 2})
		if !r.VoteGranted || r.Term != 3 || s.VotedFor != 4 || s.CurrentTerm != 3 {
			t.Fatalf("reply %+v state %+v", r, s)
		}
	})
	t.Run("rejects stale term", func(t *testing.T) {
		s := withLog(5)
		r := s.HandleRequestVote(RequestVoteArgs{Term: 4, CandidateID: 2})
		if r.VoteGranted || r.Term != 5 {
			t.Fatalf("reply %+v", r)
		}
	})
	t.Run("one vote per term", func(t *testing.T) {
		s := withLog(1)
		s.HandleRequestVote(RequestVoteArgs{Term: 2, CandidateID: 1})
		if r := s.HandleRequestVote(RequestVoteArgs{Term: 2, CandidateID: 2}); r.VoteGranted {
			t.Fatal("voted twice in term 2")
		}
		if r := s.HandleRequestVote(RequestVoteArgs{Term: 2, CandidateID: 1}); !r.VoteGranted {
			t.Fatal("a retransmitted request from the same candidate must be granted again")
		}
	})
	t.Run("newer term resets vote", func(t *testing.T) {
		s := withLog(1)
		s.HandleRequestVote(RequestVoteArgs{Term: 2, CandidateID: 1})
		if r := s.HandleRequestVote(RequestVoteArgs{Term: 3, CandidateID: 2}); !r.VoteGranted {
			t.Fatal("a new term means a new vote")
		}
	})
	t.Run("log up-to-date check", func(t *testing.T) {
		cases := []struct {
			name           string
			lastIdx, lastT int
			want           bool
		}{
			{"higher last term, shorter log", 1, 3, true},
			{"same term, longer log", 4, 2, true},
			{"same term, same length", 3, 2, true},
			{"same term, shorter log", 2, 2, false},
			{"lower last term, longer log", 9, 1, false},
		}
		for _, c := range cases {
			s := withLog(2, 1, 2, 2)
			r := s.HandleRequestVote(RequestVoteArgs{Term: 3, CandidateID: 7, LastLogIndex: c.lastIdx, LastLogTerm: c.lastT})
			if r.VoteGranted != c.want {
				t.Errorf("%s: granted=%v want %v", c.name, r.VoteGranted, c.want)
			}
		}
	})
	t.Run("leader steps down on newer term", func(t *testing.T) {
		s := withLog(3)
		s.Role, s.VotedFor = Leader, 0
		s.HandleRequestVote(RequestVoteArgs{Term: 4, CandidateID: 2, LastLogIndex: 0, LastLogTerm: 0})
		if s.Role != Follower || s.CurrentTerm != 4 {
			t.Fatalf("state %+v", s)
		}
	})
}

func TestAppendEntries(t *testing.T) {
	t.Run("heartbeat", func(t *testing.T) {
		s := withLog(2, 1, 2)
		s.Role = Candidate
		r := s.HandleAppendEntries(AppendEntriesArgs{Term: 2, PrevLogIndex: 2, PrevLogTerm: 2})
		if !r.Success || s.Role != Follower {
			t.Fatalf("reply %+v role %v; a candidate hearing from the leader becomes follower", r, s.Role)
		}
	})
	t.Run("stale leader rejected", func(t *testing.T) {
		s := withLog(5, 1)
		r := s.HandleAppendEntries(AppendEntriesArgs{Term: 3, PrevLogIndex: 1, PrevLogTerm: 1})
		if r.Success || r.Term != 5 {
			t.Fatalf("reply %+v", r)
		}
	})
	t.Run("appends", func(t *testing.T) {
		s := withLog(2, 1, 2)
		r := s.HandleAppendEntries(AppendEntriesArgs{Term: 2, PrevLogIndex: 2, PrevLogTerm: 2, Entries: []Entry{{2, "x"}, {2, "y"}}})
		if !r.Success || !eq(logTerms(s), []int{1, 2, 2, 2}) {
			t.Fatalf("reply %+v log %v", r, logTerms(s))
		}
	})
	t.Run("missing entry gives conflict index", func(t *testing.T) {
		s := withLog(3, 1, 1)
		r := s.HandleAppendEntries(AppendEntriesArgs{Term: 3, PrevLogIndex: 5, PrevLogTerm: 3})
		if r.Success || r.ConflictIndex != 3 {
			t.Fatalf("reply %+v, want ConflictIndex 3", r)
		}
	})
	t.Run("term mismatch skips whole term", func(t *testing.T) {
		s := withLog(5, 1, 2, 2, 2, 2)
		r := s.HandleAppendEntries(AppendEntriesArgs{Term: 5, PrevLogIndex: 4, PrevLogTerm: 4})
		if r.Success || r.ConflictIndex != 2 {
			t.Fatalf("reply %+v, want ConflictIndex 2 (first index of term 2)", r)
		}
	})
	t.Run("conflict truncates", func(t *testing.T) {
		s := withLog(4, 1, 2, 2)
		r := s.HandleAppendEntries(AppendEntriesArgs{Term: 4, PrevLogIndex: 1, PrevLogTerm: 1, Entries: []Entry{{4, "z"}}})
		if !r.Success || !eq(logTerms(s), []int{1, 4}) {
			t.Fatalf("log %v, want [1 4]", logTerms(s))
		}
	})
	t.Run("stale duplicate does not truncate", func(t *testing.T) {
		s := withLog(2, 1, 1, 2)
		s.HandleAppendEntries(AppendEntriesArgs{Term: 2, PrevLogIndex: 0, PrevLogTerm: 0, Entries: []Entry{{1, "a"}}})
		if !eq(logTerms(s), []int{1, 1, 2}) {
			t.Fatalf("log %v, a delayed duplicate must not delete entries", logTerms(s))
		}
	})
	t.Run("commit index uses last new entry", func(t *testing.T) {
		s := withLog(2, 1, 1, 1, 1)
		s.HandleAppendEntries(AppendEntriesArgs{Term: 2, PrevLogIndex: 1, PrevLogTerm: 1, LeaderCommit: 10})
		if s.CommitIndex != 1 {
			t.Fatalf("CommitIndex = %d, want 1 (min(leaderCommit, prev+len(entries)))", s.CommitIndex)
		}
		s.HandleAppendEntries(AppendEntriesArgs{Term: 2, PrevLogIndex: 4, PrevLogTerm: 1, Entries: []Entry{{2, "e"}}, LeaderCommit: 3})
		if s.CommitIndex != 3 {
			t.Fatalf("CommitIndex = %d, want 3", s.CommitIndex)
		}
		s.HandleAppendEntries(AppendEntriesArgs{Term: 2, PrevLogIndex: 5, PrevLogTerm: 2, LeaderCommit: 2})
		if s.CommitIndex != 3 {
			t.Fatal("CommitIndex must never go backwards")
		}
	})
	t.Run("newer term updates and clears vote", func(t *testing.T) {
		s := withLog(1)
		s.VotedFor = 3
		r := s.HandleAppendEntries(AppendEntriesArgs{Term: 6, PrevLogIndex: 0, PrevLogTerm: 0})
		if !r.Success || s.CurrentTerm != 6 || s.VotedFor != -1 || r.Term != 6 {
			t.Fatalf("reply %+v state %+v", r, s)
		}
	})
}
