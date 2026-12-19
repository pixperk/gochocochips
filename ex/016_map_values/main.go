// Maps store COPIES of their values. So this does not compile:
//
//	m["a"].count++      // cannot assign to struct field m["a"].count in map
//
// Two fixes:
//  1. read, modify, write back:   s := m["a"]; s.count++; m["a"] = s
//  2. store pointers:             map[string]*stats
//
// Maps of slices are also common, for grouping. append to a missing key
// works because the zero value of a slice (nil) can be appended to.
//
// Here we track per-member replication stats in a cluster.
package main

import (
	"fmt"
	"slices"
	"maps"
)

type stats struct {
	sent  int
	acked int
}

func main() {
	byMember := map[string]stats{"n1": {}, "n2": {}}

	// Fix 1: copy out, change, write back.
	s := byMember["n1"]
	s.sent += 3
	«byMember["n1"] = s¦???»

	// Fix 2: use pointers.
	ptrs := map[string]*stats{"n1": {}, "n2": {}}
	ptrs["n2"].acked += 5 // fine: we modify through the pointer

	fmt.Println(byMember["n1"].sent, ptrs["n2"].acked)

	// Group pods by node.
	pods := [][2]string{{"api-1", "node-a"}, {"db-0", "node-b"}, {"api-2", "node-a"}}
	byNode := map[string][]string{}
	for _, p := range pods {
		pod, node := p[0], p[1]
		byNode[node] = «append(byNode[node], pod)¦???»
	}
	for _, node := range slices.Sorted(maps.Keys(byNode)) {
		fmt.Println(node, byNode[node])
	}
}
