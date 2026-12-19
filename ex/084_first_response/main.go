// Rob Pike's "Google Search 3.0" from the 2012 talk: send the same query
// to several replicas and use whichever answers FIRST. Tail latency drops
// dramatically. Jeff Dean and Luiz Barroso call these "hedged requests"
// in "The Tail at Scale" (2013).
//
//	func First(query string, replicas ...Search) Result {
//	    c := make(chan Result, len(replicas))   // buffered: losers never block
//	    for _, r := range replicas { go func() { c <- r(query) }() }
//	    return <-c
//	}
//
// Combine with a global timeout and you have a robust read path, like a
// client reading from any etcd member with serializable reads.
package main

import (
	"fmt"
	"runtime"
	"time"
)

type Search func(q string) string

func replica(name string, delay time.Duration) Search {
	return func(q string) string {
		time.Sleep(delay)
		return name + " answered " + q
	}
}

func First(q string, timeout time.Duration, replicas ...Search) (string, bool) {
	c := make(chan string, «len(replicas)¦???»)
	for _, r := range replicas {
		go func() { c <- r(q) }()
	}
	select {
	case res := «<-c¦???»:
		return res, true
	case <-time.After(timeout):
		return "", false
	}
}

func main() {
	before := runtime.NumGoroutine()
	res, ok := First("get /keys/a", 200*time.Millisecond,
		replica("n1", 80*time.Millisecond),
		replica("n2", 5*time.Millisecond),
		replica("n3", 60*time.Millisecond))
	fmt.Println(res, ok)

	_, ok = First("get /keys/a", 10*time.Millisecond, replica("slowpoke", 100*time.Millisecond))
	fmt.Println("timed out:", !ok)

	time.Sleep(150 * time.Millisecond) // losers finish and exit, no leaks
	fmt.Println("leaked:", runtime.NumGoroutine()-before)
}
