// A Go string is a read-only sequence of BYTES, usually UTF-8.
//
//	len(s)                        number of bytes, not characters
//	utf8.RuneCountInString(s)     number of characters (runes)
//	s[i]                          a byte
//	for i, r := range s           decodes runes, i jumps by their width
//	[]rune(s)                     convert to code points
//
// Getting this wrong breaks every non-English user. Let's truncate
// a display name safely: Docker truncates container IDs to 12 chars,
// but a name like "Zoë-über-café" must be cut by RUNES, not bytes,
// or you slice a character in half.
package main

import (
	"fmt"
	"unicode/utf8"
)

func truncate(s string, n int) string {
	r := «[]rune(s)¦s»
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func main() {
	name := "Zoë-über-café"
	fmt.Println(len(name), «utf8.RuneCountInString(name)¦len(name)»)
	fmt.Println(truncate(name, 6))

	id := "4f1b2c3d4e5f6a7b8c9d0e1f"
	fmt.Println(truncate(id, 12))

	// range over a string yields byte offsets and runes.
	for i, r := range "aé😀" {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()

	// A single byte vs a rune.
	fmt.Println(name[0], string(name[0]), «string([]rune(name)[2])¦string(name[2])»)
}
