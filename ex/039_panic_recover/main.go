// panic is for programmer bugs and impossible states, not for errors
// you expect (a missing file is NOT a panic).
//
// recover() stops a panic, but ONLY when called directly inside a
// deferred function. net/http does this for every request: one buggy
// handler must not take down the whole server. It logs the panic and
// closes that connection.
//
//	defer func() {
//	    if r := recover(); r != nil {
//	        err = fmt.Errorf("panic: %v", r)
//	    }
//	}()
//
// Important: a panic in ANOTHER goroutine cannot be recovered here.
// Each goroutine needs its own recover if you want that protection.
package main

import (
	"fmt"
)

type handler func(path string) string

// safeCall runs h and converts a panic into an error. It needs a named
// result so the deferred function can set err after the panic.
func safeCall(h handler, path string) (out string, «err error¦???») {
	defer func() {
		if r := «recover()¦???»; r != nil {
			err = fmt.Errorf("handler panicked on %s: %v", path, r)
		}
	}()
	return h(path), nil
}

func buggy(path string) string {
	if path == "/crash" {
		var m map[string]int
		m["boom"] = 1 // assignment to entry in nil map
	}
	if path == "/index" {
		s := []int{1, 2, 3}
		i := len(path)
		return fmt.Sprint(s[i]) // index out of range
	}
	return "200 " + path
}

func main() {
	for _, p := range []string{"/ok", "/crash", "/index", "/still-alive"} {
		out, err := safeCall(buggy, p)
		if err != nil {
			fmt.Println("500:", err)
			continue
		}
		fmt.Println(out)
	}
}
