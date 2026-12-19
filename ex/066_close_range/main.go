// close(ch) says "no more values". After that:
//   * receives drain whatever is buffered, then return the zero value
//   * v, ok := <-ch   gives ok == false once closed AND empty
//   * for v := range ch   stops by itself when the channel is closed
//   * sending on a closed channel PANICS, closing twice PANICS
//
// So: only the SENDER closes, and only when it is truly done.
// With several senders, close after all of them finish (WaitGroup), from
// one place. Receivers never close.
package main

import (
	"fmt"
	"strings"
)

// tokenize sends each word of a log line, then closes the channel.
func tokenize(line string, out chan<- string) {
	for _, w := range strings.Fields(line) {
		out <- w
	}
	«close(out)¦// ???»
}

func main() {
	words := make(chan string)
	go tokenize("raft term 7 leader n3 elected", words)

	count := 0
	for w := «range words¦???» {
		fmt.Print(strings.ToUpper(w), " ")
		count++
	}
	fmt.Println("|", count, "words")

	// comma-ok on a closed, buffered channel
	ch := make(chan int, 2)
	ch <- 42
	close(ch)
	v, ok := <-ch
	fmt.Println(v, ok)
	v, ok = «<-ch¦???»
	fmt.Println(v, ok)
}
