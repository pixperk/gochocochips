# 131 · Raft capstone 3: surviving crashes  `[raft]` `[build]`

A Raft server that forgets its term or its vote after a crash can vote
twice in one term, and then two leaders can be elected in the same term.
A server that forgets its log can make a committed entry disappear.
Figure 2 marks three fields as **persistent**: `currentTerm`, `votedFor`,
`log[]`. They must reach "disk" before the server answers an RPC or sends
one that depends on them.

This directory contains a complete Raft (the reference solution to
exercise 130, so peek at `leader.go` and compare it with yours). Only
`persist.go` is left for you.

## The fake disk

```go
p.Save(state []byte)        // replaces everything stored
p.ReadRaftState() []byte    // whatever was last saved (empty at first boot)
```

When the harness "crashes" a server it kills it and keeps a copy of its
persister. Restarting calls `Make` again with that persister, and `Make`
calls `rf.readPersist(...)` before anything else.

## What to build (in `persist.go`)

1. **`persist()`**: encode `rf.currentTerm`, `rf.votedFor` and `rf.log`
   (in that order) with `encoding/gob` into a `bytes.Buffer`, then
   `rf.persister.Save(buf.Bytes())`. Called with `rf.mu` held.
2. **`readPersist(data)`**: if `len(data) == 0` this is a first boot,
   return without touching anything. Otherwise decode the three values in
   the same order and assign them. A decode error means a corrupt disk:
   `panic`, do not silently start empty (that would break safety).

`gob` needs to know concrete types stored in `any` fields: `int` and
`string` are pre-registered, and the KV service in exercise 132
registers its own `Op` type.

## Where persist() is called (verify, do not just trust!)

Open `handlers.go` and `leader.go` and find every call. You should find
one after each change to a persistent field:

- `stepDown` (term changes, vote cleared)
- `RequestVote` when granting a vote (votedFor changes)
- `AppendEntries` when the log changed
- `startElection` (term++ and votedFor = me)
- `Start` (log grows)

Ask yourself for each one: what goes wrong if this call were missing and
the server crashed right after?

## Done when

All tests pass, including `TestFigure8Unreliable`, which crashes and
partitions servers hundreds of times. Real systems call `fsync` here;
etcd's WAL does exactly that (and measures how slow it is).
