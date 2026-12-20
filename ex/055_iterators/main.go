// Go 1.23 added range-over-func. An iterator is just a function:
//
//	type Seq[V any] func(yield func(V) bool)
//
// The iterator calls yield for each value. If yield returns false the
// loop body did a break (or return), and the iterator MUST stop.
// Ignoring that is a runtime panic: "range function continued iteration
// after function for loop body returned false".
//
//	for v := range mySeq { ... }    // Go turns the body into yield
//
// The standard library is full of them now: maps.Keys, slices.Values,
// slices.Backward, strings.SplitSeq (1.24) ...
package main

import (
	"fmt"
	"iter"
	"slices"
)

// Backoff yields retry delays in milliseconds: base, 2*base, 4*base ...
// capped at max, forever. Infinite iterators are fine, the caller breaks.
func Backoff(base, max int) iter.Seq[int] {
	return func(yield func(int) bool) {
		d := base
		for {
			if «!yield(d)¦???» {
				return // the caller broke out of the loop
			}
			d = min(d*2, max)
		}
	}
}

// Window yields consecutive pairs from a slice: (a,b), (b,c), (c,d)...
func Window[T any](s []T) iter.«Seq2[T, T]¦???» {
	return func(yield func(T, T) bool) {
		for i := 0; i+1 < len(s); i++ {
			if !yield(s[i], s[i+1]) {
				return
			}
		}
	}
}

func main() {
	total := 0
	for d := range Backoff(100, 1000) {
		total += d
		fmt.Print(d, " ")
		if total > 3000 {
			«break¦???»
		}
	}
	fmt.Println("| total", total)

	// Iterators compose with the standard library.
	firstFive := slices.Collect(func(yield func(int) bool) {
		n := 0
		for d := range Backoff(1, 64) {
			if n == 5 || !yield(d) {
				return
			}
			n++
		}
	})
	fmt.Println(firstFive)

	commits := []int{3, 5, 9, 10}
	for prev, next := range Window(commits) {
		fmt.Printf("+%d ", next-prev)
	}
	fmt.Println()
}
