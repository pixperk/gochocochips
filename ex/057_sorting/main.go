// slices.SortFunc(s, cmp) sorts with a comparison returning an int:
// negative if a < b, zero if equal, positive if a > b.
// cmp.Compare does it for any ordered type, and cmp.Or picks the first
// non-zero result, which makes multi-key sorts a one-liner:
//
//	slices.SortFunc(pods, func(a, b Pod) int {
//	    return cmp.Or(
//	        cmp.Compare(a.Namespace, b.Namespace),
//	        cmp.Compare(b.Restarts, a.Restarts), // descending: swap a and b
//	    )
//	})
//
// On sorted data, slices.BinarySearch finds things in O(log n).
// Use SortStableFunc when equal elements must keep their input order.
package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Pod struct {
	Namespace string
	Name      string
	Restarts  int
}

func main() {
	pods := []Pod{
		{"prod", "api-2", 0}, {"dev", "api-1", 7}, {"prod", "db-0", 12},
		{"dev", "cache-0", 7}, {"prod", "api-1", 3}, {"kube-system", "coredns", 1},
	}
	// By namespace, then most restarts first, then name.
	slices.SortFunc(pods, func(a, b Pod) int {
		return cmp.Or(
			cmp.Compare(a.Namespace, b.Namespace),
			«cmp.Compare(b.Restarts, a.Restarts)¦???»,
			cmp.Compare(a.Name, b.Name),
		)
	})
	for _, p := range pods {
		fmt.Printf("%-12s %-8s %d\n", p.Namespace, p.Name, p.Restarts)
	}

	// Binary search over sorted log indexes: where does index 42 go?
	indexes := []int{3, 9, 17, 42, 77, 100}
	i, found := slices.«BinarySearch¦???»(indexes, 42)
	fmt.Println(i, found)
	i, found = slices.BinarySearch(indexes, 50)
	fmt.Println(i, found) // insertion point
}
