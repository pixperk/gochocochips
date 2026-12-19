// Channel types can be DIRECTIONAL:
//
//	chan T      send and receive
//	chan<- T    send only
//	<-chan T    receive only
//
// A bidirectional channel converts implicitly to either direction, so you
// make(chan T) once and hand out restricted views. The compiler then stops
// a consumer from sending or closing by mistake. etcd's raft.Node returns
// `Ready() <-chan Ready`: you can only read from it.
//
// Fill in the directions. The compiler will tell you if you get one wrong.
package main

import "fmt"

type Event struct {
	Kind string
	Key  string
}

// producer only sends.
func producer(out «chan<- Event¦???») {
	for _, k := range []string{"a", "b", "c"} {
		out <- Event{"PUT", k}
	}
	out <- Event{"DELETE", "b"}
	close(out)
}

// watcher returns a channel callers can only receive from.
func watcher() «<-chan Event¦???» {
	ch := make(chan Event, 4)
	go producer(ch)
	return ch
}

func main() {
	events := watcher()
	for e := range events {
		fmt.Println(e.Kind, e.Key)
	}
	// Uncomment to see the compiler protect you:
	// events <- Event{}   // invalid operation: cannot send to receive-only channel
}
