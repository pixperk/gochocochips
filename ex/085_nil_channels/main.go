// Sending to or receiving from a NIL channel blocks forever. Sounds
// useless, until you combine it with select: a case on a nil channel is
// never chosen. So setting a channel variable to nil DISABLES its case.
//
// Francesc Campoy's "Why are there nil channels in Go?" shows the classic
// use: merging two streams until BOTH are closed. Without nil, a closed
// channel is always ready (it returns zero values instantly) and your
// loop spins at 100% CPU printing zeros.
//
//	case v, ok := <-a:
//	    if !ok { a = nil; continue }   // a is done, stop selecting it
package main

import (
	"fmt"
	"slices"
)

func stream(vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			ch <- v
		}
	}()
	return ch
}

func merge(a, b <-chan int) []int {
	var out []int
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				«a = nil¦???»
				continue
			}
			out = append(out, v)
		case v, ok := <-b:
			if «!ok¦???» {
				b = nil
				continue
			}
			out = append(out, v)
		}
	}
	return out
}

func main() {
	got := merge(stream(1, 3, 5, 7), stream(2, 4))
	slices.Sort(got) // arrival order is not deterministic
	fmt.Println(got, len(got))

	var never chan int // nil
	select {
	case <-never:
		fmt.Println("impossible")
	default:
		fmt.Println("nil channel case skipped")
	}
}
