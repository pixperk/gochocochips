// Variables in Go come in a few flavours:
//
//	var name string = "etcd"    full form
//	var name = "etcd"           type inferred
//	name := "etcd"              short form, only inside functions
//
// Every variable has a ZERO VALUE if you do not set it:
// 0 for numbers, "" for strings, false for bools, nil for pointers,
// slices, maps, channels, funcs and interfaces.
// There is no "undefined" in Go. That is a big part of why Go code
// is so predictable.
//
// We are writing the first lines of chocodb, our key-value store.
package main

import "fmt"

func main() {
	var project string = "chocodb"
	«replicas := 3¦replicas ??? 3»

	// Declare a variable called ready of type bool WITHOUT a value.
	// Its zero value should print as false.
	«var ready bool¦??? ready ???»

	// Several variables at once, handy for related values.
	var (
		port    = 2379
		version = "0.1.0"
	)

	// := can also assign to two variables at once.
	«leader, term := "node-1", 7¦leader, term ??? "node-1", 7»

	fmt.Println(project, "with", replicas, "replicas, ready:", ready)
	fmt.Println("listening on port", port, "version", version)
	fmt.Println("leader is", leader, "in term", term)
}
