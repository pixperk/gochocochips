// Functional options: the configuration pattern of grpc-go, zap and
// countless Go libraries. Dave Cheney popularised it in
// "Functional options for friendly APIs" (2014).
//
//	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(...), grpc.WithUserAgent("x"))
//
// The idea: an Option is a function that edits the config. The
// constructor applies defaults first, then every option in order.
// New options never break old callers.
package main

import (
	"fmt"
	"time"
)

type Server struct {
	addr              string
	heartbeatInterval time.Duration
	electionTimeout   time.Duration
	maxEntriesPerMsg  int
}

type Option «func(*Server)¦???»

func WithHeartbeat(d time.Duration) Option {
	return func(s *Server) { s.heartbeatInterval = d }
}

func WithElectionTimeout(d time.Duration) Option {
	return func(s *Server) { s.electionTimeout = d }
}

func WithMaxEntries(n int) Option {
	return func(s *Server) { «s.maxEntriesPerMsg = n¦???» }
}

func NewServer(addr string, opts «...Option¦???») *Server {
	s := &Server{
		addr:              addr,
		heartbeatInterval: 100 * time.Millisecond,
		electionTimeout:   1 * time.Second,
		maxEntriesPerMsg:  64,
	}
	for _, opt := range opts {
		«opt(s)¦???»
	}
	return s
}

func main() {
	a := NewServer(":2380")
	b := NewServer(":2381", WithHeartbeat(50*time.Millisecond), WithMaxEntries(512))
	fmt.Printf("%+v\n%+v\n", *a, *b)
	c := NewServer(":2382", WithElectionTimeout(3*time.Second))
	fmt.Println(c.electionTimeout, c.heartbeatInterval)
}
