// Arrays have a fixed size that is part of the type: [3]int and [4]int
// are different types. Arrays are VALUES: assigning one copies it.
//
// Slices are what you actually use. A slice is a small header:
//
//	pointer to an array | len | cap
//
// len is how many elements you can see, cap is how many fit before
// append must allocate a bigger array and copy everything over.
// make([]T, len, cap) creates one, append grows it.
package main

import "fmt"

func main() {
	// Arrays copy on assignment.
	a := [3]string{"n1", "n2", "n3"}
	b := a
	b[0] = "CHANGED"
	fmt.Println(a[0], b[0])

	// A slice with length 0 and room for 4.
	peers := make([]string, «0, 4¦???»)
	fmt.Println(len(peers), cap(peers))

	peers = «append(peers, "n1", "n2")¦append("n1", "n2")»
	fmt.Println(peers, len(peers), cap(peers))

	// Slicing: s[low:high] includes low, excludes high.
	all := []int{0, 1, 2, 3, 4, 5, 6, 7}
	fmt.Println(all[2:5], all[:3], all[5:])

	// Appending past capacity allocates a new, bigger array.
	s := make([]int, 0, 2)
	for i := range 5 {
		s = append(s, i)
		fmt.Printf("len=%d cap>=len:%v\n", len(s), cap(s) >= len(s))
	}

	// A nil slice is perfectly usable: len 0, and append works.
	var empty []int
	fmt.Println(empty == nil, len(empty), «append(empty, 9)¦empty.append(9)»)
}
