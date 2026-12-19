package frames

import (
	"bytes"
	"testing"
)

func FuzzDecodeFrames(f *testing.F) {
	f.Add(EncodeFrames([][]byte{[]byte("set a 1"), []byte("del b")}))
	f.Add([]byte{})
	// Inputs found by `go test -fuzz`, kept as regression seeds:
	f.Add([]byte{0x05, 'a', 'b'})                                        // length longer than the data
	f.Add([]byte{0x80})                                                  // truncated varint
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}) // varint overflow
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, 0x0f})                          // claims a 4 GB frame

	f.Fuzz(func(t *testing.T, b []byte) {
		frames, err := DecodeFrames(b) // must never panic
		if err != nil {
			return
		}
		// Property: whatever decodes cleanly re-encodes to the same bytes.
		if again := EncodeFrames(frames); !bytes.Equal(again, b) {
			t.Fatalf("round trip mismatch: %x -> %q -> %x", b, frames, again)
		}
	})
}

func TestDecodeFrames(t *testing.T) {
	frames, err := DecodeFrames(EncodeFrames([][]byte{[]byte("x"), {}, []byte("yz")}))
	if err != nil || len(frames) != 3 || string(frames[2]) != "yz" || len(frames[1]) != 0 {
		t.Fatalf("got %q, %v", frames, err)
	}
}
