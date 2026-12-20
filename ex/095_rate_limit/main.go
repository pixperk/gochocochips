// Rate limiting with a TOKEN BUCKET: the bucket holds up to `burst`
// tokens and refills at a fixed rate. Each request takes a token; no
// token, no request (or wait for one). golang.org/x/time/rate implements
// this, and so does Kubernetes' client-go (default QPS 5, burst 10 in
// older releases).
//
// Built from channels: a buffered channel IS a bucket. A ticker goroutine
// drops a token in every interval; a select with default drops the token
// if the bucket is already full (exercise 082!). Requests receive a token
// to proceed.
package main

import (
	"fmt"
	"time"
)

type Limiter struct {
	tokens chan struct{}
	stop   chan struct{}
}

func NewLimiter(every time.Duration, burst int) *Limiter {
	l := &Limiter{tokens: make(chan struct{}, «burst¦???»), stop: make(chan struct{})}
	for range burst {
		l.tokens <- struct{}{} // start full
	}
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				select {
				case l.tokens <- struct{}{}:
				«default:¦???» // bucket full, token wasted
				}
			case <-l.stop:
				return
			}
		}
	}()
	return l
}

// Allow takes a token if one is available right now.
func (l *Limiter) Allow() bool {
	select {
	case «<-l.tokens¦???»:
		return true
	default:
		return false
	}
}

func (l *Limiter) Stop() { close(l.stop) }

func main() {
	l := NewLimiter(20*time.Millisecond, 3)
	defer l.Stop()

	allowed := 0
	for range 10 { // a burst of 10 requests at once
		if l.Allow() {
			allowed++
		}
	}
	fmt.Println("burst allowed:", allowed)

	time.Sleep(50 * time.Millisecond) // about 2 tokens refill
	refilled := 0
	for range 10 {
		if l.Allow() {
			refilled++
		}
	}
	fmt.Println("after 50ms, 1 to 3 more allowed:", refilled >= 1 && refilled <= 3)
}
