// Performance work starts with MEASURING, and in Go the first thing to
// measure in a hot path is allocations: every heap allocation is work for
// the garbage collector later.
//
//	go test -bench . -benchmem ./exercises/<this dir>     ns/op, B/op, allocs/op
//	testing.AllocsPerRun(100, func() { ... })            exact count, usable in a test
//
// etcd's MVCC layer builds keys like this on every single read and write.
// The tests here enforce an ALLOCATION BUDGET: rewrite the two functions so
// they produce the same output with at most 1 allocation each.
//
// Tools for the job:
//   - strings.Builder with b.Grow(n) up front: one allocation for the result
//   - strconv.AppendInt(dst, n, 10): writes digits without a temporary string
//   - make([]T, 0, n) when you know the final size, instead of growing by append
//   - fmt.Sprintf is convenient and allocates freely; keep it out of hot loops
package keys

import (
	"fmt"
	"strconv"
	"strings"
)

// RevisionKey returns "<namespace>/<name>@<rev>", for example "default/web@42".
func RevisionKey(namespace, name string, rev int64) string {
«	var b strings.Builder
	b.Grow(len(namespace) + 1 + len(name) + 1 + 20)
	b.WriteString(namespace)
	b.WriteByte('/')
	b.WriteString(name)
	b.WriteByte('@')
	var digits [20]byte
	b.Write(strconv.AppendInt(digits[:0], rev, 10))
	return b.String()
¦	return fmt.Sprintf("%s/%s@%d", namespace, name, rev) + ""
»}

// Prefixed returns each name with the prefix in front.
func Prefixed(prefix string, names []string) []string {
«	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, prefix+n)
	}
	return out[:len(out):len(out)]
¦	var out []string
	for _, n := range names {
		out = append(out, prefix+n)
	}
	return out
»}

// These keep every import used, whichever version of the functions you write.
var _ = fmt.Sprint
var _ = strconv.Itoa
var _ = strings.ToUpper
