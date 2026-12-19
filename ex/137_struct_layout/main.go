// Memory layout matters when you have millions of something (log entries,
// cache items, KV pairs).
//
// 1. PADDING. Each field is aligned to its size: an int64 must start at a
//    multiple of 8. A bool squeezed between two int64s wastes 7 bytes.
//    Ordering fields from largest to smallest removes most padding.
//    unsafe.Sizeof shows the real size. (The fieldalignment analyzer in
//    golang.org/x/tools finds these for you.)
//
// 2. FALSE SHARING. CPUs move memory in 64-byte cache lines. Two counters
//    updated by different cores but sitting in the SAME line make the cores
//    fight over it, even though they never touch each other's counter.
//    Padding each hot counter to its own cache line fixes it. The Go
//    runtime and many lock-free libraries do this.
//
// Shrink Entry to 24 bytes by reordering fields (do not remove any), and pad
// shardCounter to a full 64-byte line. Sizes below assume a 64-bit machine.
package main

import (
	"fmt"
	"unsafe"
)

type Entry struct {
«	Index     int64
	Term      int64
	Committed bool
	Applied   bool
	Deleted   bool
¦	Committed bool
	Index     int64
	Applied   bool
	Term      int64
	Deleted   bool
»}

type shardCounter struct {
	n int64
	_ [«56¦0»]byte // pad to 64 bytes so neighbours live on different cache lines
}

func main() {
	fmt.Println("Entry:", unsafe.Sizeof(Entry{}), "bytes")
	fmt.Println("one million entries:", unsafe.Sizeof(Entry{})*1_000_000/1_000_000, "MB")
	fmt.Println("shardCounter:", unsafe.Sizeof(shardCounter{}), "bytes")
	var counters [4]shardCounter
	a := uintptr(unsafe.Pointer(&counters[0]))
	b := uintptr(unsafe.Pointer(&counters[1]))
	fmt.Println("distance between counters:", b-a)
}
