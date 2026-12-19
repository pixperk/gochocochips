package choco

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

// Sealed holds the starter files (for `choco reset`) and the reference
// solution (for `choco solution`). It is stored lightly scrambled in .sealed/
// so you do not see spoilers by accident while browsing the repo. It is a
// speed bump, not a vault: the honor system does the rest.
type Sealed struct {
	Starter  map[string]string `json:"starter"`
	Solution map[string]string `json:"solution"`
}

func sealKey(id string) []byte {
	k := sha256.Sum256([]byte("gochocochips/" + id))
	return k[:]
}

func xor(b, key []byte) {
	for i := range b {
		b[i] ^= key[i%len(key)]
	}
}

func loadSealed(root, id string) (*Sealed, error) {
	b, err := os.ReadFile(filepath.Join(root, ".sealed", id+".choco"))
	if err != nil {
		return nil, err
	}
	xor(b, sealKey(id))
	zr, err := zlib.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, err
	}
	var s Sealed
	return &s, json.Unmarshal(raw, &s)
}
