// Structs group fields. Pointers let functions change what you pass them.
//
//	type Member struct { ID string; Addr string }
//	m := Member{ID: "n1", Addr: "10.0.0.1:2380"}   // name your fields!
//	p := &m                                         // pointer to m
//	p.Addr = "..."                                  // auto-dereference, no -> needed
//
// Go passes EVERYTHING by value. A function that receives a struct gets
// a copy. To modify the caller's struct, take a pointer: func f(m *Member).
//
// Structs are comparable with == if all their fields are.
package main

import "fmt"

type Member struct {
	ID      string
	Addr    string
	Learner bool // a non-voting member that is catching up (etcd has these)
}

// promote turns a learner into a voting member. It must change the caller's value.
func promote(m «*Member¦Member») {
	m.Learner = false
}

func main() {
	m := Member{ID: "n4", Addr: "10.0.0.4:2380", Learner: true}
	promote(«&m¦m»)
	fmt.Printf("%+v\n", m)

	// new(T) allocates a zeroed T and returns a pointer.
	p := new(Member)
	p.ID = "n5"
	fmt.Println(p.ID, p.Addr == "", p.Learner)

	// Anonymous structs are great for one-off data, like test tables.
	cfg := struct {
		Name     string
		Replicas int
	}{«"chocodb", 3¦???»}
	fmt.Println(cfg.Name, cfg.Replicas)

	a := Member{ID: "n1"}
	b := Member{ID: "n1"}
	fmt.Println(a == b, &a == &b) // same values, different addresses
}
