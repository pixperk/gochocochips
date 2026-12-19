// Go has ONE loop keyword: for. It covers every shape:
//
//	for i := 0; i < 3; i++ { }     classic
//	for cond { }                   while
//	for { }                        forever (break out)
//	for i := range 3 { }           range over an int (Go 1.22+): 0, 1, 2
//	for i, v := range slice { }    range over a slice
//
// Real world: Kubernetes retries failed operations with exponential
// backoff (k8s.io/apimachinery/pkg/util/wait.Backoff). The delay doubles
// every step but never goes above a cap. Let's print that schedule.
package main

import (
	"fmt"
	"time"
)

func main() {
	delay := 100 * time.Millisecond
	maxDelay := 2 * time.Second

	// Print 7 retry steps using range over an int.
	for step := «range 7¦???» {
		fmt.Printf("retry %d after %v\n", step+1, delay)
		delay *= 2
		if delay > maxDelay {
			delay = maxDelay
		}
	}

	// A while-style loop: halve until we are under 300ms.
	d := maxDelay
	for «d >= 300*time.Millisecond¦???» {
		d /= 2
	}
	fmt.Println("first delay under 300ms:", d)

	// continue skips the rest of this iteration, break leaves the loop.
	for i := 1; ; i++ {
		if i%2 == 0 {
			«continue¦???»
		}
		if i > 7 {
			break
		}
		fmt.Print(i, " ")
	}
	fmt.Println()
}
