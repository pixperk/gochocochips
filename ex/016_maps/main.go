// Maps are Go's hash tables: map[KeyType]ValueType.
//
//	m := map[string]int{}       or make(map[string]int)
//	m["a"] = 1                  set
//	v := m["missing"]           zero value (0), no error!
//	v, ok := m["a"]             "comma ok": ok tells you if it was there
//	delete(m, "a")              remove
//
// Writing to a nil map panics. Reading from one is fine.
// Iteration order is RANDOM on purpose, so never rely on it:
// sort the keys when output order matters.
//
// We are counting HTTP requests per path from an access log.
package main

import (
	"fmt"
	"slices"
	"maps"
)

func main() {
	log := []string{"/keys/a", "/health", "/keys/a", "/keys/b", "/health", "/keys/a"}

	hits := «make(map[string]int)¦???»
	for _, path := range log {
		hits[path]++ // missing keys start at 0, so this just works
	}

	// Comma ok: distinguish "zero" from "missing".
	if n, ok := hits["/metrics"]; «!ok¦???» {
		fmt.Println("/metrics never requested", n)
	}

	delete(hits, "/health")

	// Print in a stable order.
	keys := slices.Sorted(maps.Keys(hits))
	for _, k := range keys {
		fmt.Println(k, hits[k])
	}
	fmt.Println("distinct paths:", «len(hits)¦???»)
}
