// When callers need DATA from an error, define an error type.
// The standard library does this with *os.PathError {Op, Path, Err}.
//
//	type StatusError struct { Code int; Msg string }
//	func (e *StatusError) Error() string { ... }
//
// errors.As walks the chain looking for a value of that type and, if it
// finds one, stores it in the variable you pass a pointer to:
//
//	var se *StatusError
//	if errors.As(err, &se) { use se.Code }
//
// Implementing Unwrap() error on your type lets Is/As see what it wraps.
package main

import (
	"errors"
	"fmt"
)

type StatusError struct {
	Code int
	Msg  string
	Err  error // the underlying cause, may be nil
}

func (e *StatusError) Error() string { return fmt.Sprintf("%d %s", e.Code, e.Msg) }
func (e *StatusError) «Unwrap() error¦???» { return e.Err }

var ErrQuota = errors.New("quota exceeded")

func call(path string) error {
	switch path {
	case "/keys/a":
		return nil
	case "/keys/big":
		return fmt.Errorf("PUT %s: %w", path, &StatusError{Code: 413, Msg: "too large", Err: ErrQuota})
	default:
		return fmt.Errorf("GET %s: %w", path, &StatusError{Code: 404, Msg: "not found"})
	}
}

func main() {
	for _, p := range []string{"/keys/a", "/keys/big", "/keys/zzz"} {
		err := call(p)
		var se «*StatusError¦???»
		if errors.As(err, «&se¦se») {
			fmt.Printf("%s -> code=%d quota=%v | %v\n", p, se.Code, errors.Is(err, ErrQuota), err)
			continue
		}
		fmt.Println(p, "-> ok")
	}
}
