// defer schedules a call to run when the surrounding function returns,
// no matter how it returns. It is how Go code releases resources:
//
//	f, err := os.Open(name)
//	if err != nil { return err }
//	defer f.Close()
//
// Two rules people get wrong:
//  1. Deferred calls run in LIFO order (last deferred, first run).
//  2. The ARGUMENTS of a deferred call are evaluated immediately,
//     at the defer statement, not when the call finally runs.
//
// This one compiles already. It prints the wrong thing.
// Fix the code so the output matches. Watch the order of the
// "release" lines and the value printed by the last one.
package main

import "fmt"

func handle(req string) {
	fmt.Println("lock", req)
	defer fmt.Println("unlock", req)

	fmt.Println("open file for", req)
	defer fmt.Println("close file for", req)

	fmt.Println("working on", req)
}

func counter() {
	n := 1
	// We want this line to print the FINAL value of n (3), so the
	// deferred work must read n when it runs, not when it is deferred.
	// Hint: a deferred closure reads variables at run time.
	«defer func() { fmt.Println("n at return:", n) }()¦defer fmt.Println("n at return:", n)»
	n++
	n++
}

func main() {
	handle("get /keys/a")
	counter()
}
