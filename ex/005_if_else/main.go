// if in Go has no parentheses, braces are mandatory, and it can run a
// short statement first. The variables it declares live only inside
// the if/else chain:
//
//	if n, err := strconv.Atoi(s); err != nil {
//	    // handle err
//	} else {
//	    // use n
//	}
//
// This shape is everywhere in Go code. Get comfortable with it.
//
// We are validating ports from a config file.
package main

import (
	"fmt"
	"strconv"
)

func classify(raw string) string {
	«if port, err := strconv.Atoi(raw); err != nil¦if port, err := strconv.Atoi(raw) ??? err != nil» {
		return raw + ": not a number"
	} else if port < 1 || port > 65535 {
		return raw + ": out of range"
	} «else if port < 1024¦??? port < 1024» {
		return raw + ": privileged, needs root"
	} else {
		return raw + ": ok"
	}
}

func main() {
	for _, p := range []string{"2379", "80", "70000", "http"} {
		fmt.Println(classify(p))
	}
}
