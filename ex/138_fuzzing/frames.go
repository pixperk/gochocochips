// FUZZING (built into go test since Go 1.18) throws random, mutated inputs
// at a function, looking for panics and broken properties. It is shockingly
// good at finding the bounds checks you forgot in parsers, which is exactly
// where untrusted bytes enter your program.
//
//	func FuzzDecode(f *testing.F) {
//	    f.Add([]byte{...})                  // seed corpus
//	    f.Fuzz(func(t *testing.T, b []byte) { Decode(b) })   // must not panic
//	}
//
//	go test -fuzz=FuzzDecode ./exercises/<this dir>     (runs until you stop it)
//
// Plain `go test` runs only the seeds, so the crashing inputs the fuzzer
// found are added as seeds below: they are now regression tests. Fix
// DecodeFrames so none of them panic and the round-trip property holds.
//
// The format: each frame is a uvarint length followed by that many bytes.
// (gRPC, protobuf and many wire protocols use varint lengths.)
package frames

import (
	"encoding/binary"
	"errors"
)

var ErrMalformed = errors.New("malformed frame")

// MaxFrame protects against a 4-byte input claiming a 4 GB frame.
const MaxFrame = 1 << 20

func EncodeFrames(frames [][]byte) []byte {
	var out []byte
	for _, f := range frames {
		out = binary.AppendUvarint(out, uint64(len(f)))
		out = append(out, f...)
	}
	return out
}

func DecodeFrames(b []byte) ([][]byte, error) {
	var frames [][]byte
	for len(b) > 0 {
		n, k := binary.Uvarint(b)
		if «k <= 0¦false» { // 0: buffer too short, negative: overflow
			return nil, ErrMalformed
		}
		b = b[k:]
		if «n > MaxFrame || n > uint64(len(b))¦false» {
			return nil, ErrMalformed
		}
		frames = append(frames, b[:n])
		b = b[n:]
	}
	return frames, nil
}
