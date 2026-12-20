// Errors are values. A function that can fail returns an error as its
// LAST result, and the caller checks it right away:
//
//	n, err := strconv.Atoi(s)
//	if err != nil {
//	    return 0, fmt.Errorf("parse replicas: %w", err)
//	}
//
// No exceptions, no hidden control flow. Boring on purpose.
// errors.New makes a simple error, fmt.Errorf formats one.
//
// Below, parseReplicas must reject non-numbers, zero and even counts
// (a 4 node Raft cluster tolerates no more failures than a 3 node one).
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func parseReplicas(s string) «(int, error)¦???» {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if n <= 0 {
		return 0, «errors.New("replicas must be positive")¦???»
	}
	if n%2 == 0 {
		return 0, fmt.Errorf("replicas must be odd, got %d", n)
	}
	return n, «nil¦???»
}

func main() {
	for _, in := range []string{"3", "four", "0", "4", "5"} {
		n, err := parseReplicas(in)
		«if err != nil¦if ???» {
			fmt.Printf("%-5s error: %v\n", in, err)
			continue
		}
		fmt.Printf("%-5s ok: %d\n", in, n)
	}
}
