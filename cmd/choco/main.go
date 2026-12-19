// Command choco is the gochocochips exercise runner.
//
//	go run ./cmd/choco          check exercises in order, stop at the first one to fix
//	go run ./cmd/choco watch    same, but re-check every time you save
//	go run ./cmd/choco hint     reveal the next hint for your current exercise (free!)
//	go run ./cmd/choco help     everything else
package main

import (
	"os"

	"github.com/pixperk/gochocochips/internal/choco"
)

func main() {
	os.Exit(choco.Main(os.Args[1:]))
}
