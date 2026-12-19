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
// Each player has its own inbound channel, so the order is always
// ping, pong, ping, pong.
package main

import "fmt"

type ball struct{ hits int }

func player(name string, in chan *ball, out chan *ball, done chan bool, rounds int) {
	for {
		b := «<-in¦???» // wait for the ball
		if b.hits >= rounds {
			done <- true
			return
		}
		b.hits++
		fmt.Println(name, b.hits)
		«out <- b¦???» // hit it to the other player
	}
}

func main() {
	toPing, toPong := make(chan *ball), make(chan *ball)
	done := «make(chan bool)¦???»
	go player("ping", toPing, toPong, done, 6)
	go player("pong", toPong, toPing, done, 6)
	toPing <- new(ball) // serve to ping
	<-done
	fmt.Println("game over")
}
