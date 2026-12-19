// The nil interface gotcha. A rite of passage.
//
// An interface value is a pair: (type, value). It is nil only when BOTH
// are nil. If you put a nil *MyError into an error interface, the
// interface holds (type=*MyError, value=nil), and that is NOT nil.
//
//	func f() error {
//	    var e *MyError = nil
//	    return e            // returns a NON-nil error!
//	}
//
// The Go FAQ has an entry about this ("Why is my nil error value not
// equal to nil?"). The fix: return a literal nil when there is no error,
// and declare result variables as the interface type, not the pointer.
//
// This program compiles. It reports a failure that did not happen.
package main

import "fmt"

type ValidationError struct{ Field string }

func (e *ValidationError) Error() string { return "invalid field " + e.Field }

func validate(name string) error {
	«var verr error¦var verr *ValidationError»
	if name == "" {
		verr = &ValidationError{Field: "name"}
	}
	return verr
}

func main() {
	for _, n := range []string{"chocodb", ""} {
		if err := validate(n); err != nil {
			fmt.Printf("%q rejected: %v\n", n, err)
		} else {
			fmt.Printf("%q accepted\n", n)
		}
	}
	var p *ValidationError
	var e error = p
	fmt.Println(p == nil, e == nil) // this line is a quiz, leave it
}
