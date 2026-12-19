// Functions in Go can:
//   * return several values           func f() (int, error)
//   * take a variable number of args  func sum(xs ...int) int
//   * be values you pass around       func apply(f func(int) int)
//   * capture variables (closures)    the inner func keeps them alive
//
// A closure that remembers state is a tiny object without a class.
// Below, nextID hands out monotonically increasing request IDs, the way
// a client tags each request so it can match responses later.
package main

import (
	"errors"
	"fmt"
)

func idGenerator(prefix string) func() string {
	n := 0
	return func() string {
		«n++¦???»
		return fmt.Sprintf("%s-%d", prefix, n)
	}
}

// divmod returns two values.
func divmod(a, b int) «(int, int)¦???» {
	return a / b, a % b
}

// sum accepts any number of ints. Inside, xs is a []int.
func sum(«xs ...int¦xs ???») int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}

// retry calls op up to attempts times and returns the last error.
func retry(attempts int, op func(try int) error) error {
	var err error
	for i := 1; i <= attempts; i++ {
		if err = op(i); err == nil {
			return nil
		}
	}
	return err
}

func main() {
	next := idGenerator("req")
	fmt.Println(next(), next(), next())

	q, r := divmod(17, 5)
	fmt.Println(q, r)

	fmt.Println(sum(), sum(1, 2, 3))
	nums := []int{10, 20, 30}
	fmt.Println(sum(«nums...¦nums»)) // spread a slice into variadic args

	err := retry(3, func(try int) error {
		fmt.Println("try", try)
		if try < 2 {
			return errors.New("flaky")
		}
		return nil
	})
	fmt.Println("err:", err)
}
