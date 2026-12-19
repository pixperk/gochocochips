// Go never converts between types for you. Not even int to float64.
// You convert explicitly with T(value):
//
//	var n int = 3
//	f := float64(n) / 2   // 1.5
//
// A classic trap: string(65) is "A" (a rune), NOT "65".
// To turn a number into its decimal text, use strconv.Itoa.
//
// Here we report Docker image sizes. The registry gives us bytes,
// humans want megabytes with one decimal.
package main

import (
	"fmt"
	"strconv"
)

func main() {
	sizes := []int64{5_242_880, 77_594_624, 1_234_567}
	var total int64
	for _, s := range sizes {
		total += s
	}

	// Integer division throws away the fraction. Convert first!
	mb := «float64(total)¦total» / (1024 * 1024)
	fmt.Printf("total: %.1f MB\n", mb)

	layers := len(sizes) // int
	avg := float64(total) / «float64(layers)¦layers»
	fmt.Printf("average layer: %.0f bytes\n", avg)

	// Build the label "layers:3". string(layers) would give a control character.
	label := "layers:" + «strconv.Itoa(layers)¦string(layers)»
	fmt.Println(label)

	// And back again: text to number, with an error to check.
	n, err := strconv.Atoi("42")
	fmt.Println(n+1, err)
}
