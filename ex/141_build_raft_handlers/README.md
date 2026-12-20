# 141 · Raft capstone 1: the receiver rules  `[raft]` `[build]`

Welcome to the capstone. Over four build exercises you will assemble a
real Raft, tested against an unreliable network, with crashes and
partitions, then put a linearizable key-value store on top of it.

Keep the Raft paper open, especially **Figure 2**:
https://raft.github.io/raft.pdf. Everything here is a line of that figure.

We start with the part you can test without any concurrency: what a
server does when it RECEIVES `RequestVote` and `AppendEntries`. Pure
functions on a state struct. You have already written pieces of this in
exercises 024, 025 and 026.

## What to build (in `fig2.go`, package `fig2`)

The types are described here; declare them yourself exactly as written.

```go
type Role int
const (Follower Role = iota; Candidate; Leader)

type Entry struct { Term int; Command string }

type State struct {
    CurrentTerm int
    VotedFor    int     // -1 means "nobody this term"
    Log         []Entry // Log[0] is a dummy entry with Term 0
    CommitIndex int
    Role        Role
}

func NewState() *State   // term 0, VotedFor -1, Log with just the dummy, Follower

type RequestVoteArgs  struct { Term, CandidateID, LastLogIndex, LastLogTerm int }
type RequestVoteReply struct { Term int; VoteGranted bool }

type AppendEntriesArgs struct {
    Term, LeaderID, PrevLogIndex, PrevLogTerm int
    Entries      []Entry
    LeaderCommit int
}
type AppendEntriesReply struct { Term int; Success bool; ConflictIndex int }

func (s *State) HandleRequestVote(a RequestVoteArgs) RequestVoteReply
func (s *State) HandleAppendEntries(a AppendEntriesArgs) AppendEntriesReply
```

## Rules for both handlers (do these first)

1. If `a.Term > CurrentTerm`: set `CurrentTerm = a.Term`, `VotedFor = -1`,
   `Role = Follower`. (Any message from the future demotes you.)
2. Always reply with your (possibly updated) `CurrentTerm`.
3. If `a.Term < CurrentTerm`: reject (VoteGranted / Success false).

## HandleRequestVote

Grant the vote only if BOTH:
- you have not voted this term, or already voted for this same candidate
  (a retransmitted request must get the same answer), and
- the candidate's log is at least as up to date as yours: its last term
  is higher, or the last terms are equal and its last index is >= yours.

When granting, set `VotedFor = CandidateID`.

## HandleAppendEntries

After the term rules, a message with `a.Term == CurrentTerm` comes from
the legitimate leader: set `Role = Follower` (a candidate that hears from
the leader gives up).

1. **Missing entry.** If `PrevLogIndex` is beyond your last index: reject,
   with `ConflictIndex = lastIndex + 1`.
2. **Term mismatch** at `PrevLogIndex`: reject, with `ConflictIndex` set to
   the FIRST index in your log that has the same term as the mismatching
   entry (so the leader can skip a whole term at once instead of one
   entry per round trip).
3. **Merge entries.** For each new entry: if you already have an entry at
   that index with the same term, skip it. On the first CONFLICT (same
   index, different term) truncate your log there and append all the
   remaining new entries. Never truncate when there is no conflict:
   a stale, duplicated RPC must not delete newer entries.
4. Reply `Success = true`.
5. **Commit.** If `LeaderCommit > CommitIndex`, set
   `CommitIndex = min(LeaderCommit, PrevLogIndex + len(Entries))`.
   (Not your last index: entries after the ones this message vouched for
   may not match the leader.)

## Done when

Every subtest passes. Exercise 142 drops your handler logic into a live,
concurrent cluster.
