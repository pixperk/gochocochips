// [raft] Step 5: counting votes.
//
// A candidate votes for itself, then asks every peer. Votes can arrive
// late, twice (networks duplicate packets) or from a peer that is
// not even in the cluster anymore. A map keyed by peer ID handles
// duplicates for free, and a set of members filters strangers.
//
// Go has no built-in set type. The idiom is map[K]struct{}:
// struct{} takes zero bytes, so it is a set of keys and nothing else.
package main

import "fmt"

type vote struct {
	from    string
	granted bool
}

func won(members []string, self string, votes []vote) bool {
	cluster := make(map[string]struct{}, len(members))
	for _, m := range members {
		cluster[m] = «struct{}{}¦???»
	}
	granted := map[string]bool{self: true}
	for _, v := range votes {
		if _, ok := cluster[v.from]; «!ok¦???» {
			continue // ignore votes from non-members
		}
		granted[v.from] = v.granted // a later duplicate just overwrites
	}
	yes := 0
	for _, g := range granted {
		if g {
			yes++
		}
	}
	return yes > «len(members)/2¦???»
}

func main() {
	members := []string{"n1", "n2", "n3", "n4", "n5"}
	fmt.Println(won(members, "n1", []vote{{"n2", true}, {"n3", true}}))
	fmt.Println(won(members, "n1", []vote{{"n2", true}, {"n2", true}, {"n2", true}}))
	fmt.Println(won(members, "n1", []vote{{"n2", true}, {"ghost", true}, {"n9", true}}))
	fmt.Println(won(members, "n1", []vote{{"n2", true}, {"n3", false}, {"n4", true}}))
}
