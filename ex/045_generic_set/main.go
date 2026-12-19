// Generic TYPES. Kubernetes replaced its copy-pasted sets.String,
// sets.Int, sets.Int64 ... with one generic type in
// k8s.io/apimachinery/pkg/util/sets:
//
//	type Set[T comparable] map[T]Empty
//
// Methods on a generic type repeat the type parameter in the receiver:
//
//	func (s Set[T]) Has(item T) bool
package main

import (
	"cmp"
	"fmt"
	"slices"
)

type Set[T comparable] map[T]struct{}

func New[T comparable](items ...T) Set[T] {
	s := Set[T]{}
	s.Insert(items...)
	return s
}

func (s «Set[T]¦Set») Insert(items ...T) {
	for _, it := range items {
		s[it] = struct{}{}
	}
}

func (s Set[T]) Has(item T) bool {
	_, ok := s[item]
	return ok
}

func (s Set[T]) Intersection(other Set[T]) Set[T] {
	out := Set[T]{}
	for it := range s {
		if «other.Has(it)¦???» {
			out.Insert(it)
		}
	}
	return out
}

func (s Set[T]) Difference(other Set[T]) Set[T] {
	out := Set[T]{}
	for it := range s {
		if !other.Has(it) {
			out.Insert(it)
		}
	}
	return out
}

// List returns sorted items. It needs ordering, so it is a function with
// a stricter constraint, not a method (methods cannot add constraints).
func List[T cmp.Ordered](s Set[T]) []T {
	out := make([]T, 0, len(s))
	for it := range s {
		out = append(out, it)
	}
	slices.Sort(out)
	return out
}

func main() {
	desired := New("n1", "n2", "n3", "n4")
	actual := New("n2", "n3", "n5")
	fmt.Println("keep:  ", List(desired.Intersection(actual)))
	fmt.Println("create:", List(desired.Difference(actual)))
	fmt.Println("delete:", List(«actual.Difference(desired)¦???»))
	ports := New(2379, 2380)
	fmt.Println(ports.Has(2379), ports.Has(80))
}
