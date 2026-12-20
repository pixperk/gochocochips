// fmt is smarter than it looks. The verbs you will use constantly:
//
//	%v    default format          %+v   with field names
//	%#v   Go syntax               %T    the type
//	%q    quoted string           %x    hex
//	%5d   width 5                 %-8s  left aligned, width 8
//	%.2f  2 decimals              %w    wrap an error (Errorf only)
//
// If a type has a String() string method, it satisfies fmt.Stringer
// and %v prints whatever String returns. etcd's raft.StateType does
// exactly this so logs say "StateLeader" instead of "2".
package main

import "fmt"

type StateType int

const (
	StateFollower StateType = iota
	StateCandidate
	StateLeader
)

var stateNames = [...]string{"StateFollower", "StateCandidate", "StateLeader"}

func (s StateType) «String() string¦???» {
	return stateNames[s]
}

type Peer struct {
	ID    uint64
	Match uint64
	State StateType
}

func main() {
	p := Peer{ID: 0x2a, Match: 17, State: StateLeader}
	fmt.Printf("%v\n", p)
	fmt.Printf("%+v\n", p)
	fmt.Printf("%T\n", p)
	fmt.Printf("%q %x\n", "node", p.ID)
	fmt.Printf("[%5d] [%-8s] [%.2f]\n", 42, "left", 3.14159)
	fmt.Println(StateCandidate)
	s := fmt.«Sprintf¦???»("peer %d is %v", p.ID, p.State)
	fmt.Println(s)
}
