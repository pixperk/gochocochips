// Classify errors by BEHAVIOR, not by concrete type.
//
// Docker and containerd use the errdefs package: an error is "not found"
// if anything in its chain has a method NotFound(). Each layer can use its
// own error types, and the HTTP layer still maps them to status codes:
//
//	type ErrNotFound interface { NotFound() }
//	func IsNotFound(err error) bool { var e ErrNotFound; return errors.As(err, &e) }
//
// errors.As works with an INTERFACE target too: it finds the first error
// in the chain that implements it. That is the trick.
package main

import (
	"errors"
	"fmt"
)

type notFoundError interface{ NotFound() }
type conflictError interface{ Conflict() }

// Two unrelated packages, each with its own error type.
type missingImage struct{ ref string }

func (e missingImage) Error() string { return "no such image: " + e.ref }
func (missingImage) NotFound()       {}

type nameInUse struct{ name string }

func (e nameInUse) Error() string { return "name already in use: " + e.name }
«func (nameInUse) Conflict()       {}¦// ??? nameInUse should be classified as a conflict»

func IsNotFound(err error) bool {
	var e notFoundError
	return errors.As(err, &e)
}

func IsConflict(err error) bool {
	var e «conflictError¦???»
	return errors.As(err, &e)
}

func httpStatus(err error) int {
	switch {
	case err == nil:
		return 200
	case IsNotFound(err):
		return 404
	case IsConflict(err):
		return 409
	}
	return 500
}

func main() {
	errs := []error{
		nil,
		fmt.Errorf("create container: %w", missingImage{"nginx:9"}),
		fmt.Errorf("create container: %w", nameInUse{"db"}),
		errors.New("disk on fire"),
	}
	for _, e := range errs {
		fmt.Println(httpStatus(e), e)
	}
}
