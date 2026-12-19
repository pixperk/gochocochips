# 144 · Raft capstone 4: a linearizable KV store  `[raft]` `[build]`

The final piece of chocodb: a key-value service that uses Raft to agree on
the order of operations. Every operation, **including Get**, goes through
the log, which makes the store linearizable: it behaves as if there were
one copy of the data and operations happened one at a time.

This directory contains the full Raft from exercises 142 and 143. Its API:

```go
rf.Start(cmd any) (index, term int, isLeader bool)   // propose, returns immediately
// committed entries arrive on the applyCh you passed to Make, in order:
type ApplyMsg struct { Command any; CommandIndex int; CommandTerm int }
```

`kv_types.go` gives you the RPC types (`GetArgs`, `PutAppendArgs`, their
replies, `Err` values) and the `Op` struct that goes into the log.

## What to build (in `kv.go`)

### The server

```go
func StartKVServer(rf *Raft, applyCh chan ApplyMsg) *KVServer
func (kv *KVServer) Get(args *GetArgs, reply *GetReply)
func (kv *KVServer) PutAppend(args *PutAppendArgs, reply *PutAppendReply)
func (kv *KVServer) Kill()
```

1. **Apply loop.** `StartKVServer` starts a goroutine that ranges over
   `applyCh`. For each message, type-assert `msg.Command.(Op)` and apply it
   to a `map[string]string`:
   `Put` replaces, `Append` concatenates, `Get` just reads
   (`ErrNoKey` if missing). After `Kill`, keep draining `applyCh` without
   applying, so Raft's applier never blocks forever.

2. **Duplicate detection.** Networks lose replies, so clients retry, and a
   retried `Append` must not be applied twice. Each request carries
   `(ClientID, Seq)`, with Seq increasing per client. Keep
   `lastSeq map[int64]int64` and only apply a Put/Append whose Seq is
   greater than the last one applied for that client. This table is
   rebuilt deterministically on every server, because every server
   applies the same log.

3. **Waiting for your entry.** A handler builds an `Op`, calls `rf.Start`.
   Not leader: reply `ErrWrongLeader`. Otherwise register a buffered
   channel for that log **index** (the wait registry from exercise 102),
   and wait for the apply loop to deliver the result for that index, or
   for a timeout (about 600ms), which also means `ErrWrongLeader`.

4. **Lost leadership.** A different entry can end up at your index if you
   lost leadership after `Start`. So the apply loop must report which
   `(ClientID, Seq)` it actually applied at that index; if it is not
   yours, reply `ErrWrongLeader` and let the client retry elsewhere.

### The client

```go
func MakeClerk(net *Network, n int, servers func(i int) *KVServer) *Clerk
func (ck *Clerk) Get(key string) string     // "" if missing
func (ck *Clerk) Put(key, value string)
func (ck *Clerk) Append(key, value string)
```

Give each Clerk a unique ID (an `atomic.Int64` counter works), increment
`Seq` once per operation (NOT per retry: retries must keep the same Seq),
and loop over servers until one succeeds. Send through the network:

```go
s := ck.servers(i)
ok := ck.net.Call(-1, i, func() { s.Get(&args, &reply) })
```

Remember which server last succeeded and try it first next time.

## Done when

All tests pass, including concurrent clients appending through leader
failures and an unreliable network without a single duplicate or lost
append. Congratulations: that is the core of etcd, Consul and TiKV.
