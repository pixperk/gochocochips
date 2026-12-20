// io.Reader and io.Writer are the most important interfaces in Go:
//
//	type Reader interface { Read(p []byte) (n int, err error) }
//	type Writer interface { Write(p []byte) (n int, err error) }
//
// Because they are tiny, they compose like Lego:
//
//	io.Copy(dst, src)            pump a Reader into a Writer
//	io.MultiWriter(a, b)         write to both, like tee
//	io.TeeReader(r, w)           everything read from r is also written to w
//	io.LimitReader(r, n)         stop after n bytes (protect against huge bodies!)
//	strings.NewReader, bytes.Buffer, os.File, net.Conn, http bodies ...
//
// Write your own Writer: a byte counter, like the one Docker uses to
// report pull progress.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"
)

type countingWriter struct{ n int64 }

func (c *countingWriter) Write(p []byte) (int, error) {
	c.n += int64(len(p))
	return «len(p), nil¦???»
}

func main() {
	layer := strings.NewReader(strings.Repeat("chocolate chips ", 1000))

	var counter countingWriter
	hasher := sha256.New() // a hash is an io.Writer too
	var head bytes.Buffer

	// Read at most 4096 bytes, and send them to the hasher AND the counter.
	limited := io.«LimitReader¦???»(layer, 4096)
	w := io.MultiWriter(hasher, «&counter¦counter»)
	tee := io.TeeReader(limited, w)

	// Keep only the first 16 bytes in head; discard the rest.
	if _, err := io.CopyN(&head, tee, 16); err != nil {
		panic(err)
	}
	if _, err := io.Copy(io.Discard, tee); err != nil {
		panic(err)
	}
	fmt.Printf("head=%q\n", head.String())
	fmt.Println("bytes:", counter.n)
	fmt.Printf("sha256:%x\n", hasher.Sum(nil)[:6])
}
