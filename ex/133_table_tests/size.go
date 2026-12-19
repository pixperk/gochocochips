// This chapter is about TESTS. Here the graded file is size_test.go, a
// table-driven test, the shape the Go project itself uses everywhere:
//
//	tests := []struct{ name string; in string; want int64; wantErr bool }{ ... }
//	for _, tc := range tests {
//	    t.Run(tc.name, func(t *testing.T) { ... })   // one subtest per row
//	}
//
// Subtests give each row its own name in the output, let you run one with
// go test -run 'TestParseSize/mebibytes', and keep going after a failure.
//
// Fill the blanks in size_test.go. One row will then catch a real bug in
// ParseSize below: fix that too. (kubectl and Docker parse sizes like this
// for memory limits: 512Mi, 2Gi.)
package size

import (
	"errors"
	"strconv"
	"strings"
)

var ErrSyntax = errors.New("invalid size")

var units = []struct {
	suffix string
	mult   int64
}{
	{"KiB", 1 << 10}, {"MiB", 1 << 20}, {"GiB", 1 << 30},
	{"KB", 1000}, {"MB", 1000 * 1000}, {"GB", «1000 * 1000 * 1000¦1 << 30»},
	{"B", 1},
}

// ParseSize parses "<digits><unit>", for example "512MiB" or "10KB".
func ParseSize(s string) (int64, error) {
	for _, u := range units {
		num, ok := strings.CutSuffix(s, u.suffix)
		if !ok {
			continue
		}
		n, err := strconv.ParseInt(num, 10, 64)
		if err != nil || n < 0 || strings.HasPrefix(num, "+") {
			return 0, ErrSyntax
		}
		return n * u.mult, nil
	}
	return 0, ErrSyntax
}
