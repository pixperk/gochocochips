# 142 · Raft capstone 2: elections and replication  `[raft]` `[build]`

Now Raft comes alive: real goroutines, timers, and a simulated network
that drops, delays and partitions messages. The test harness is modelled
on the MIT 6.5840 Raft lab: it starts 3 or 5 servers, cuts them off, heals
them, and checks that every server applies the same commands in the same
order.

## What is given (read these first, they are short)

| File | What it has |
|---|---|
| `types.go` | RPC argument/reply structs, `Entry`, `ApplyMsg`, `Role` |
| `network.go` | the simulated network: `Call(from, to, fn) bool` |
| `raft.go` | `Raft` struct, `Make`, `GetState`, `Kill`, the `ticker` and `applier` goroutines, `sendRequestVote`, `sendAppendEntries` |
| `handlers.go` | `RequestVote` and `AppendEntries` receivers: your exercise 141, adapted |
| `persist.go` | a fake disk; `persist()` is a no-op until exercise 143 |

The `ticker` goroutine checks every 10ms: a leader sends heartbeats every
50ms via `broadcastAppendEntries()`, anyone else starts an election when
`electionDeadline` passes via `startElection()`. Both are called **with
`rf.mu` held**.

## What you write: `leader.go`

Six functions, stubbed out for you. Golden rules that apply to all of them:

- **Never** hold `rf.mu` during a network call. Copy what you need, then
  send from a new goroutine (`go func() { ... }()`), and re-lock to
  process the reply. (Exercise 075!)
- When a reply comes back, **re-check that nothing changed**: you are
  still a candidate/leader, and `rf.currentTerm` is still the term you
  sent with. Old replies from previous terms must be ignored.
- If any reply has a higher term, call `rf.stepDown(reply.Term)`.

### Step 1: `startElection()`
Become `Candidate`, increment `currentTerm`, vote for yourself
(`votedFor = me`), call `rf.persist()` and `rf.resetElectionTimer()`.
Build one `RequestVoteArgs` (your last log index and term) and send it to
every other peer in its own goroutine. Count granted votes (start at 1).
As soon as votes > n/2, still a candidate in the same term,
call `becomeLeader()`. (Exercise 099 is this, with real goroutines.)

### Step 2: `becomeLeader()`
Role `Leader`. `nextIndex[i] = lastIndex()+1` for every server,
`matchIndex` all zero except your own (`= lastIndex()`). Then send a
round of heartbeats immediately with `broadcastAppendEntries()` so
followers do not start elections.

### Step 3: `broadcastAppendEntries()` and `replicateTo(peer)`
For each peer: `prev := nextIndex[peer]-1`; args carry `PrevLogIndex`,
`PrevLogTerm`, a **copy** of `log[prev+1:]` (the slice must not alias the
log you keep appending to) and your `commitIndex`. Send in a goroutine.
On the reply:
- success: `matchIndex[peer] = max(old, prev+len(entries))`, `nextIndex
  = match+1`, then `advanceCommitIndex()`. Use `max` because replies can
  arrive out of order.
- failure with `ConflictIndex > 0`: move `nextIndex[peer]` back to it
  (clamped to `[1, lastIndex()+1]`). The next heartbeat retries.

### Step 4: `advanceCommitIndex()`
Find the highest `N > commitIndex` such that a majority (counting
yourself) has `matchIndex >= N` **and** `log[N].Term == currentTerm`
(Figure 8 rule, exercise 054). Set `commitIndex = N` and wake the applier
with `rf.applyCond.Broadcast()`.

### Step 5: `Start(command)`
If not leader (or killed): return `-1, currentTerm, false`. Otherwise
append `Entry{Term: currentTerm, Command: command}`, persist, update your
own `matchIndex`, kick off replication, and return
`(index, term, true)` immediately. Do not wait for commitment.

## Running

`go test -race ./exercises/142_build_raft_cluster/` (about 30 seconds).
`go test -run TestInitialElection ...` to focus on one test. Tests are
listed roughly in the order you will make them pass: elections first,
then agreement, then failures.

Debugging tip: add `log.Printf` lines guarded by a `const debug = false`,
and print `rf.me`, `rf.currentTerm` and `rf.role` on every line.
