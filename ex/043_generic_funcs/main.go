// Generics (Go 1.18+) let one function work for many types:
//
//	func Map[T, U any](xs []T, f func(T) U) []U
//
// [T, U any] declares TYPE PARAMETERS. any means "no requirements".
// Usually Go infers the type arguments from the call, so you just write
// Map(nums, strconv.Itoa).
//
// Classic functional helpers are a good first contact. (Do not go
// overboard in real code: a plain for loop is often clearer.)
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func Filter«[T any]¦???»(xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	acc := init
	for _, x := range xs {
		acc = «f(acc, x)¦???»
	}
	return acc
}

func main() {
	ports := []int{2379, 2380, 6443, 10250}
	fmt.Println(Map(ports, strconv.Itoa))
	fmt.Println(Filter(ports, func(p int) bool { return p < 3000 }))
	fmt.Println(Reduce(ports, 0, func(sum, p int) int { return sum + p }))

	names := []string{"etcd", "kube-apiserver", "kubelet"}
	upper := Map(names, strings.ToUpper)
	lens := Map(names, func(s string) int { return len(s) })
	fmt.Println(upper, lens)
	// Explicit type arguments are allowed when inference cannot help.
	fmt.Println(Reduce«[string, string]¦???»(names, "", func(a, s string) string { return a + s[:1] }))
}
