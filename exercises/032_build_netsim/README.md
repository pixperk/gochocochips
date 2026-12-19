# 032 · Build: a simulated network  `[raft]` `[build]`

This is a **build exercise**. There are no blanks to fill. You get a goal,
step by step instructions and a test file that grades you. Every test you
make pass raises your score, so partial progress counts.

Run it with `go run ./cmd/choco` as usual, or directly with
`go test ./exercises/032_build_netsim/` while you work.

## Why

Distributed systems are tested against networks that misbehave. etcd's
raft package is tested by passing messages through a fake network
(`rafttest`), and the MIT 6.5840 Raft labs use a `labrpc` package that can
cut servers off. We will build a tiny version now and grow it later.

No goroutines yet: messages simply wait in per-node inboxes until someone
reads them.

## What to build (in `netsim.go`, package `netsim`)

1. A type `Message` with three exported fields:
   `From string`, `To string`, `Payload string`.

2. A type `Network` (a struct, fields are up to you) and a constructor
   `func NewNetwork() *Network`.
   Tip: a `map[string][]Message` for inboxes and a `map[string]bool`
   for disconnected nodes are enough.

3. `func (n *Network) Register(id string)` adds a node with an empty inbox.
   Registering an existing node must not wipe its inbox.

4. `func (n *Network) Send(m Message) bool` appends `m` to the inbox of
   `m.To` and returns `true`. It returns `false` and delivers nothing when:
   - `m.To` or `m.From` was never registered, or
   - either `m.From` or `m.To` is disconnected (a cut cable drops traffic
     in both directions).

5. `func (n *Network) Inbox(id string) []Message` returns every pending
   message for `id`, **in the order they were sent**, and empties the inbox.
   For an unknown id return `nil`.

6. `func (n *Network) Disconnect(id string)` and
   `func (n *Network) Reconnect(id string)`.
   Messages already sitting in an inbox stay there when a node disconnects.

7. `func (n *Network) Delivered() int` returns how many messages
   `Send` has successfully delivered in total.

## Done when

`go test` passes all subtests. Stuck? `go run ./cmd/choco hint`.
