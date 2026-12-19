«package raft

import (
	"sync"
	"sync/atomic"
	"time"
)

type applied struct {
	clientID, seq int64
	value         string
	err           Err
}

// KVServer is a linearizable key-value store replicated with Raft.
type KVServer struct {
	mu      sync.Mutex
	rf      *Raft
	dead    atomic.Bool
	data    map[string]string
	lastSeq map[int64]int64 // highest applied Seq per client (dedupe)
	waiters map[int]chan applied
}

// StartKVServer wraps rf. It consumes applyCh.
func StartKVServer(rf *Raft, applyCh chan ApplyMsg) *KVServer {
	kv := &KVServer{rf: rf, data: map[string]string{}, lastSeq: map[int64]int64{}, waiters: map[int]chan applied{}}
	go kv.applyLoop(applyCh)
	return kv
}

func (kv *KVServer) Kill() { kv.dead.Store(true) }

func (kv *KVServer) applyLoop(applyCh chan ApplyMsg) {
	for msg := range applyCh {
		if kv.dead.Load() {
			continue // keep draining so Raft never blocks
		}
		op := msg.Command.(Op)
		kv.mu.Lock()
		res := applied{clientID: op.ClientID, seq: op.Seq, err: OK}
		switch op.Kind {
		case "Get":
			v, ok := kv.data[op.Key]
			res.value = v
			if !ok {
				res.err = ErrNoKey
			}
		default:
			if op.Seq > kv.lastSeq[op.ClientID] {
				if op.Kind == "Put" {
					kv.data[op.Key] = op.Value
				} else {
					kv.data[op.Key] += op.Value
				}
				kv.lastSeq[op.ClientID] = op.Seq
			}
		}
		if ch, ok := kv.waiters[msg.CommandIndex]; ok {
			delete(kv.waiters, msg.CommandIndex)
			ch <- res
		}
		kv.mu.Unlock()
	}
}

func (kv *KVServer) submit(op Op) applied {
	idx, _, isLeader := kv.rf.Start(op)
	if !isLeader {
		return applied{err: ErrWrongLeader}
	}
	ch := make(chan applied, 1)
	kv.mu.Lock()
	kv.waiters[idx] = ch
	kv.mu.Unlock()
	select {
	case res := <-ch:
		if res.clientID != op.ClientID || res.seq != op.Seq {
			return applied{err: ErrWrongLeader} // someone else's entry took our index
		}
		return res
	case <-time.After(600 * time.Millisecond):
		kv.mu.Lock()
		delete(kv.waiters, idx)
		kv.mu.Unlock()
		return applied{err: ErrWrongLeader}
	}
}

func (kv *KVServer) Get(args *GetArgs, reply *GetReply) {
	res := kv.submit(Op{Kind: "Get", Key: args.Key, ClientID: args.ClientID, Seq: args.Seq})
	reply.Err, reply.Value = res.err, res.value
}

func (kv *KVServer) PutAppend(args *PutAppendArgs, reply *PutAppendReply) {
	res := kv.submit(Op{Kind: args.Op, Key: args.Key, Value: args.Value, ClientID: args.ClientID, Seq: args.Seq})
	reply.Err = res.err
}

var clientIDs atomic.Int64

// Clerk is a client. It is not safe for concurrent use (one per goroutine).
type Clerk struct {
	net     *Network
	servers func(i int) *KVServer
	n       int
	leader  int
	id      int64
	seq     int64
}

func MakeClerk(net *Network, n int, servers func(i int) *KVServer) *Clerk {
	return &Clerk{net: net, n: n, servers: servers, id: clientIDs.Add(1)}
}

func (ck *Clerk) Get(key string) string {
	ck.seq++
	args := GetArgs{Key: key, ClientID: ck.id, Seq: ck.seq}
	for {
		var reply GetReply
		s := ck.servers(ck.leader)
		if ck.net.Call(-1, ck.leader, func() { s.Get(&args, &reply) }) {
			switch reply.Err {
			case OK:
				return reply.Value
			case ErrNoKey:
				return ""
			}
		}
		ck.leader = (ck.leader + 1) % ck.n
	}
}

func (ck *Clerk) putAppend(key, value, op string) {
	ck.seq++
	args := PutAppendArgs{Op: op, Key: key, Value: value, ClientID: ck.id, Seq: ck.seq}
	for {
		var reply PutAppendReply
		s := ck.servers(ck.leader)
		if ck.net.Call(-1, ck.leader, func() { s.PutAppend(&args, &reply) }) && reply.Err == OK {
			return
		}
		ck.leader = (ck.leader + 1) % ck.n
	}
}

func (ck *Clerk) Put(key, value string)    { ck.putAppend(key, value, "Put") }
func (ck *Clerk) Append(key, value string) { ck.putAppend(key, value, "Append") }
¦package raft

// Read README.md, then build the KV server and the Clerk here.
»