// Constraints say what a type parameter must support. A constraint is an
// interface, and it may list types:
//
//	type Number interface { ~int | ~int64 | ~float64 }
//
// The ~ means "this type OR any type whose underlying type is it". Without
// ~, a user-defined type Millis int64 would not qualify.
//
// The standard library ships useful ones:
//	comparable     usable with == (map keys, dedup)
//	cmp.Ordered    usable with < > (ints, floats, strings)
package main

import (
	"cmp"
	"fmt"
)

type Number interface {
	«~int | ~int64 | ~float64¦int | int64 | float64»
}

func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func Max[T «cmp.Ordered¦any»](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Dedup[T «comparable¦any»](xs []T) []T {
	seen := map[T]bool{}
	var out []T
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

type Millis int64 // a named type, like time.Duration

func main() {
	latencies := []Millis{12, 40, 7}
	fmt.Println(Sum(latencies))
	fmt.Println(Sum([]float64{0.5, 0.25}))
	fmt.Println(Max(3, 9), Max("etcd", "consul"), Max(2.5, -1.0))
	fmt.Println(Dedup([]string{"n1", "n2", "n1", "n3", "n2"}))
}
