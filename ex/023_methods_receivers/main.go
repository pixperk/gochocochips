// A method is a function with a receiver:
//
//	func (c Counter) Value() int   value receiver: works on a COPY
//	func (c *Counter) Inc()        pointer receiver: can modify c
//
// Rule of thumb from the Go wiki: if any method needs a pointer receiver,
// give ALL methods pointer receivers, so the type behaves consistently.
// Also use pointers for big structs and for anything holding a mutex.
//
// This rate counter never counts. Fix the receivers.
package main

import "fmt"

type RateCounter struct {
	name  string
	count int
	limit int
}

func (r «*RateCounter¦RateCounter») Hit() bool {
	if r.count >= r.limit {
		return false
	}
	r.count++
	return true
}

func (r «*RateCounter¦RateCounter») Reset() { r.count = 0 }

func (r *RateCounter) String() string {
	return fmt.Sprintf("%s: %d/%d", r.name, r.count, r.limit)
}

func main() {
	rc := &RateCounter{name: "login", limit: 3}
	for i := 1; i <= 5; i++ {
		fmt.Println("attempt", i, "allowed:", rc.Hit())
	}
	fmt.Println(rc)
	rc.Reset()
	fmt.Println(rc)

	// Methods are values too ("method values").
	hit := rc.Hit
	hit()
	hit()
	fmt.Println(rc)
}
