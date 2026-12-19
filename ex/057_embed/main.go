// //go:embed bakes files into your binary at compile time. One static
// binary, no "where are my templates" at deploy time. Migrations, web
// assets, default configs, SQL: all common uses.
//
//	//go:embed banner.txt
//	var banner string            // a single file as string or []byte
//
//	//go:embed *.sql
//	var migrations embed.FS      // many files as a read-only filesystem
//
// The directive must sit DIRECTLY above the variable, the file paths are
// relative to the source file's directory, and you must import "embed"
// (use _ "embed" if you only embed into a string).
// embed.FS implements fs.FS, so fs.ReadDir, fs.ReadFile and http.FS work on it.
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed «banner.txt¦???»
var banner string

//go:embed «*.sql¦???»
var migrations embed.FS

func main() {
	fmt.Print(banner)
	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		panic(err)
	}
	for _, e := range entries { // ReadDir returns entries sorted by name
		b, _ := fs.«ReadFile(migrations, e.Name())¦???»
		first := strings.SplitN(string(b), "\n", 2)[0]
		fmt.Printf("%s: %s\n", e.Name(), first)
	}
}
