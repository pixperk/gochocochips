// Pattern: a broker goroutine that OWNS its state. No mutex at all:
// subscribe, unsubscribe and publish are messages to one goroutine,
// which is the only code touching the subscriber map. "Share memory by
// communicating", made concrete. Watch APIs like etcd's Watch and
// Kubernetes informers fan events out to many listeners like this.
//
// Each subscriber gets a buffered channel. A slow subscriber must not
// stall everyone, so publish uses select default and counts drops.
package main

import (
	"fmt"
	"slices"
	"sync"
)

type Broker struct {
	subscribe   chan chan string
	unsubscribe chan chan string
	publish     chan string
	stop        chan struct{}
	drops       int
	wg          sync.WaitGroup
}

func NewBroker() *Broker {
	b := &Broker{
		subscribe:   make(chan chan string),
		unsubscribe: make(chan chan string),
		publish:     make(chan string),
		stop:        make(chan struct{}),
	}
	b.wg.Add(1)
	go b.loop()
	return b
}

func (b *Broker) loop() {
	defer b.wg.Done()
	subs := map[chan string]struct{}{}
	for {
		select {
		case s := <-b.subscribe:
			subs[s] = struct{}{}
		case s := «<-b.unsubscribe¦???»:
			delete(subs, s)
			close(s)
		case msg := <-b.publish:
			for s := range subs {
				select {
				case s <- msg:
				default:
					b.drops++
				}
			}
		case <-b.stop:
			for s := range subs {
				«close(s)¦// ???»
			}
			return
		}
	}
}

func (b *Broker) Subscribe(buf int) chan string {
	s := make(chan string, buf)
	b.subscribe <- s
	return s
}
func (b *Broker) Unsubscribe(s chan string) { b.unsubscribe <- s }
func (b *Broker) Publish(msg string)        { b.publish <- msg }
func (b *Broker) Stop()                     { close(b.stop); b.wg.Wait() }

func drain(s chan string) []string {
	var got []string
	for m := range s {
		got = append(got, m)
	}
	return got
}

func main() {
	b := NewBroker()
	fast := b.Subscribe(10)
	slow := b.Subscribe(1)
	quitter := b.Subscribe(10)

	b.Publish("PUT /a")
	b.Unsubscribe(quitter)
	b.Publish("PUT /b")
	b.Publish("DELETE /a")
	b.Stop()

	fmt.Println("fast:", drain(fast))
	fmt.Println("slow:", drain(slow))
	q := drain(quitter)
	slices.Sort(q)
	fmt.Println("quitter:", q)
	fmt.Println("drops:", b.drops)
}
