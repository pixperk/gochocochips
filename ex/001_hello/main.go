// Welcome to gochocochips!
//
// Every exercise is a tiny program that is broken in some way.
// Your job: fix it so it compiles and prints exactly what is expected.
// Look for ??? marks, they show you where something is missing.
//
// This first one is easy. Go programs start in the function main,
// inside package main. To print, we use the fmt package from the
// standard library. But a package has to be imported before you use it.
//
// Go is strict: an import you do not use is a compile error, and
// using a package you did not import is too.
package main

import «"fmt"»

func main() {
	fmt.Println("Hello, gopher!")
}
