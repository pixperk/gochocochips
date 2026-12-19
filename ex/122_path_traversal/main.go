// Path traversal: the user controls part of a file path.
//
//	filepath.Join("/srv/snapshots", "../../etc/passwd")  ==  "/etc/passwd"
//
// Join cleans the path, which RESOLVES the ".." and walks right out of
// your directory. Docker, Kubernetes (subPath volumes) and Helm have all
// shipped CVEs in this family.
//
// Defences, best first:
//   - os.Root (Go 1.24): open files relative to a directory, the OS
//     refuses to escape it, symlinks included.
//   - filepath.IsLocal(p) (Go 1.20): true only if p is relative, has no
//     "..", is not empty, and on Windows is not a reserved name like NUL.
//   - Never trust a check done on the string BEFORE cleaning it.
//
// Here we validate snapshot names before reading them.
package main

import (
	"errors"
	"fmt"
	"path/filepath"
)

var ErrBadPath = errors.New("invalid snapshot path")

const root = "/var/lib/chocodb/snapshots"

func snapshotPath(userPath string) (string, error) {
	if «!filepath.IsLocal(userPath)¦len(userPath) == 0» {
		return "", fmt.Errorf("%w: %q", ErrBadPath, userPath)
	}
	return filepath.Join(root, userPath), nil
}

func main() {
	for _, p := range []string{
		"0007.snap",
		"2026/12/0008.snap",
		"../../../etc/passwd",
		"/etc/shadow",
		"ok/../../escape.snap",
		"",
	} {
		full, err := snapshotPath(p)
		if err != nil {
			fmt.Println("REJECT", err)
			continue
		}
		fmt.Println("ALLOW ", filepath.ToSlash(full))
	}
}
