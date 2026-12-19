// Since Go 1.21 the slices package does the boring work for you:
//
//	slices.Contains(s, v)     slices.Index(s, v)
//	slices.Sort(s)            slices.Reverse(s)
//	slices.Max(s)             slices.Equal(a, b)
//	slices.DeleteFunc(s, f)   slices.Insert(s, i, v...)
//
// And the built-in copy(dst, src) copies min(len(dst), len(src)) elements.
//
// Below we manage a Kubernetes-style list of node names.
package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	nodes := []string{"worker-3", "control-1", "worker-1", "worker-2", "spot-9"}

	slices.Sort(nodes)
	fmt.Println(nodes)

	fmt.Println(slices.Contains(nodes, "worker-2"), slices.Index(nodes, "worker-1"))

	// Drop every spot instance (they vanish without notice).
	nodes = slices.«DeleteFunc¦???»(nodes, func(n string) bool {
		return strings.HasPrefix(n, "spot-")
	})
	fmt.Println(nodes)

	// Put a new control plane node right after control-1.
	nodes = slices.Insert(nodes, «1¦???», "control-2")
	fmt.Println(nodes)

	// copy needs a destination with LENGTH, not just capacity.
	backup := make([]string, «len(nodes)¦0»)
	n := copy(backup, nodes)
	fmt.Println(n, slices.Equal(backup, nodes))

	ports := []int{2379, 6443, 10250}
	fmt.Println(slices.Max(ports))
}
