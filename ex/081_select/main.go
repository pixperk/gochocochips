// select waits on several channel operations and runs whichever is ready
// first (a random one if several are ready, to avoid starvation):
//
//	select {
//	case msg := <-inbox:
//	case out <- v:
//	case <-quit:
//	    return
//	}
//
// It is the beating heart of every event loop in Go. etcd's raft node is
// one big for { select { ... } } over proposals, incoming messages, ticks
// and the application's acknowledgements.
//
// Below, a tiny node loop handles proposals and messages until stopped.
package main

import "fmt"

func node(propc <-chan string, recvc <-chan string, stopc <-chan struct{}, log *[]string, done chan<- struct{}) {
	for {
		«select¦???» {
		case p := <-propc:
			*log = append(*log, "propose "+p)
		case m := «<-recvc¦???»:
			*log = append(*log, "recv "+m)
		case <-stopc:
			*log = append(*log, "stopped")
			close(done)
			return
		}
	}
}

func main() {
	propc := make(chan string)
	recvc := make(chan string)
	stopc := make(chan struct{})
	done := make(chan struct{})
	var log []string
	go node(propc, recvc, stopc, &log, done)

	propc <- "set a 1"
	recvc <- "heartbeat from n2"
	propc <- "set b 2"
	close(stopc)
	«<-done¦???»
	for _, l := range log {
		fmt.Println(l)
	}
}
