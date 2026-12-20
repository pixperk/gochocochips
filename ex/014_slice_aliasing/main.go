// The most famous slice bug.
//
// Two slices can share the same underlying array. If one of them appends
// while there is spare capacity, it writes into memory the other one can
// see. No error, no panic, just corrupted data.
//
// The fix is the FULL slice expression s[low:high:max]. It caps the new
// slice's capacity at max-low, so the next append is forced to copy.
// Or copy explicitly with slices.Clone.
//
// Here a batcher splits a list of pending writes into a "first batch"
// and keeps the rest. Then it tags the first batch with a marker...
// and the marker overwrites a pending write. Fix it without changing
// anything except the line marked FIX.
package main

import "fmt"

func main() {
	pending := []string{"put a", "put b", "put c", "put d"}

	batch := «pending[0:2:2]¦pending[0:2]» // FIX: the batch must not share spare capacity
	batch = append(batch, "commit")

	fmt.Println("batch:  ", batch)
	fmt.Println("pending:", pending)

	// Same lesson, different shape: a function that "only adds" to its input.
	base := make([]int, 3, 10)
	x := withExtra(base, 7)
	y := withExtra(base, 8)
	fmt.Println(x, y)
}

// withExtra returns s plus one more element, without touching s's array.
func withExtra(s []int, v int) []int {
	out := «append(s[:len(s):len(s)], v)¦append(s, v)»
	return out
}
