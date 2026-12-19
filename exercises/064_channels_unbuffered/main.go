// Channels connect goroutines. "Do not communicate by sharing memory;
// instead, share memory by communicating." (Effective Go)
//
//	ch := make(chan string)   // unbuffered
//	ch <- "hi"                // send: blocks until a receiver takes it
//	msg := <-ch               // receive: blocks until a sender sends
//
// An unbuffered channel is a RENDEZVOUS: sender and receiver meet, the
// value changes hands, both continue. That handoff is also a
// synchronisation point: everything the sender did before the send is
// visible to the receiver after the receive.
//
// Ping pong between two goroutines, a tradition since Rob Pike's talks.
package main

import "fmt"

type ball struct{ hits int }

func player(name string, table chan *ball, done chan bool, rounds int) {
	for {
		b := ??? // wait for the ball
		if b.hits >= rounds {
			done <- true
			return
		}
		b.hits++
		fmt.Println(name, b.hits)
		??? // hit it back
	}
}

func main() {
	table := make(chan *ball)
	done := ???
	go player("ping", table, done, 6)
	go player("pong", table, done, 6)
	table <- new(ball) // serve
	<-done
	fmt.Println("game over")
}
