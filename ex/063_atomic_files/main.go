// Writing a file "in place" is dangerous: if the process crashes halfway,
// the file is half old, half new, and your config or snapshot is corrupt.
// The standard recipe (used by etcd for snapshots, by kubelet for its
// checkpoints, by every serious database):
//
//  1. write to a TEMP file in the SAME directory
//  2. f.Sync()   flush it to the disk, not just the OS cache
//  3. f.Close()
//  4. os.Rename(tmp, final)   atomic on POSIX: readers see old or new, never half
//
// Same directory matters: rename is only atomic within one filesystem.
// Then list snapshots with filepath.WalkDir, which visits files in
// lexical order, so zero-padded names sort correctly.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(«dir¦""», ".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp) // no-op after a successful rename
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.«Sync()¦???»; err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.«Rename(tmp, path)¦???»
}

func main() {
	root, err := os.MkdirTemp("", "chocodb-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(root)
	snaps := filepath.Join(root, "snap")
	os.MkdirAll(snaps, 0o755)

	for i, state := range []string{"a=1", "a=1 b=2", "a=1 b=2 c=3"} {
		name := filepath.Join(snaps, fmt.Sprintf("%016d.snap", (i+1)*100))
		if err := writeAtomic(name, []byte(state)); err != nil {
			panic(err)
		}
	}
	writeAtomic(filepath.Join(root, "member.json"), []byte(`{"id":2}`))

	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if !d.IsDir() && strings.HasSuffix(path, ".snap") {
			b, _ := os.ReadFile(path)
			fmt.Printf("%s -> %s\n", filepath.ToSlash(rel), b)
		}
		return nil
	})
	leftovers, _ := filepath.Glob(filepath.Join(snaps, ".tmp-*"))
	fmt.Println("temp files left behind:", len(leftovers))
}
