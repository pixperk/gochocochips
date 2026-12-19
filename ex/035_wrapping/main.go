// Wrapping adds context while keeping the original error inspectable.
//
//	fmt.Errorf("load snapshot %s: %w", name, err)   %w wraps: errors.Is/As see err
//	fmt.Errorf("load snapshot %s: %v", name, err)   %v flattens to text: the chain is cut
//
// The resulting message reads like a stack of reasons:
//
//	start node: restore: load snapshot 0007.snap: unexpected EOF
//
// Each layer adds what IT knows (which file, which step), nothing more.
// errors.Unwrap peels one layer off.
package main

import (
	"errors"
	"fmt"
	"io"
)

func readSnapshot(name string) error {
	return io.ErrUnexpectedEOF
}

func restore() error {
	if err := readSnapshot("0007.snap"); err != nil {
		return fmt.Errorf("load snapshot %s: «%w¦%v»", "0007.snap", err)
	}
	return nil
}

func startNode() error {
	if err := restore(); err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	return nil
}

func main() {
	err := fmt.Errorf("start node: %w", startNode())
	fmt.Println(err)
	fmt.Println("truncated snapshot?", errors.Is(err, io.ErrUnexpectedEOF))

	// Peel layers one at a time.
	layers := 0
	for e := err; e != nil; e = «errors.Unwrap(e)¦???» {
		layers++
	}
	fmt.Println("layers:", layers)
}
