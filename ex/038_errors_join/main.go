// Validation should report EVERY problem at once, not one per retry.
// Kubernetes builds a field.ErrorList for each object it validates.
// Since Go 1.20 the standard library has errors.Join:
//
//	err := errors.Join(err1, nil, err2)   // nils are dropped; all nil gives nil
//	errors.Is(err, err2)                  // true, Is/As search every branch
//
// The joined message puts each error on its own line.
package main

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRequired = errors.New("required")

type FieldError struct {
	Field  string
	Reason error
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Reason.Error() }
func (e *FieldError) Unwrap() error { return e.Reason }

type ClusterSpec struct {
	Name     string
	Replicas int
	Image    string
}

func validate(s ClusterSpec) error {
	var errs []error
	if s.Name == "" {
		errs = append(errs, &FieldError{"spec.name", ErrRequired})
	}
	if s.Replicas%2 == 0 {
		errs = append(errs, &FieldError{"spec.replicas", fmt.Errorf("must be odd, got %d", s.Replicas)})
	}
	if !strings.Contains(s.Image, ":") {
		errs = append(errs, &FieldError{"spec.image", errors.New("must include a tag")})
	}
	return «errors.Join(errs...)¦???»
}

func main() {
	good := ClusterSpec{Name: "chocodb", Replicas: 3, Image: "chocodb:v1"}
	fmt.Println("good:", validate(good))

	bad := ClusterSpec{Replicas: 4, Image: "chocodb"}
	err := validate(bad)
	fmt.Println("bad:")
	fmt.Println(err)
	fmt.Println("missing required field?", errors.Is(err, «ErrRequired¦???»))

	var fe *FieldError
	if errors.As(err, &fe) {
		fmt.Println("first field error:", fe.Field)
	}
}
