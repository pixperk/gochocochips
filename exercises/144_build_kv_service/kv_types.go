package raft

// This file is GIVEN: the RPC types of the KV service.

import "encoding/gob"

// Err is a KV reply status.
type Err string

const (
	OK             Err = "OK"
	ErrNoKey       Err = "ErrNoKey"
	ErrWrongLeader Err = "ErrWrongLeader"
)

type GetArgs struct {
	Key      string
	ClientID int64
	Seq      int64
}
type GetReply struct {
	Err   Err
	Value string
}
type PutAppendArgs struct {
	Op       string // "Put" or "Append"
	Key      string
	Value    string
	ClientID int64
	Seq      int64
}
type PutAppendReply struct{ Err Err }

// Op is what goes into the Raft log.
type Op struct {
	Kind     string // "Get", "Put", "Append"
	Key      string
	Value    string
	ClientID int64
	Seq      int64
}

func init() { gob.Register(Op{}) }

