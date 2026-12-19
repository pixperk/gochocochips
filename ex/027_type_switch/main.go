// When you hold an interface value, you can ask what is inside:
//
//	s, ok := v.(string)       type assertion, comma-ok form never panics
//	switch x := v.(type) {    type switch: x has the concrete type in each case
//	case int:  ...
//	case *Pod: ...
//	}
//
// Kubernetes informers deliver watch events and a handler often type
// switches on the object. A delete can even deliver a special
// DeletedFinalStateUnknown wrapper when the watch missed the actual
// delete; real controllers must unwrap it. Let's do the same.
package main

import "fmt"

type Pod struct{ Name, Node string }
type Service struct{ Name string; Port int }

// DeletedFinalStateUnknown mirrors k8s.io/client-go/tools/cache.
type DeletedFinalStateUnknown struct {
	Key string
	Obj any
}

func describe(obj any) string {
	switch o := obj.«(type)¦???» {
	case *Pod:
		return "pod " + o.Name + " on " + o.Node
	case *Service:
		return fmt.Sprintf("service %s:%d", o.Name, o.Port)
	case DeletedFinalStateUnknown:
		return "tombstone(" + «describe(o.Obj)¦???» + ")"
	case nil:
		return "nothing"
	default:
		return fmt.Sprintf("unknown %T", o)
	}
}

func main() {
	events := []any{
		&Pod{"api-7f9", "node-a"},
		&Service{"chocodb", 2379},
		DeletedFinalStateUnknown{Key: "default/db-0", Obj: &Pod{"db-0", "node-b"}},
		nil,
		42,
	}
	for _, e := range events {
		fmt.Println(describe(e))
	}

	// Comma-ok assertion: safe even when the type does not match.
	var v any = "hello"
	if n, ok := v.«(int)¦???»; !ok {
		fmt.Println("not an int, got zero value", n)
	}
}
