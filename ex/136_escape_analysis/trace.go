// ESCAPE ANALYSIS: the compiler decides whether each value can live on the
// stack (free) or must go to the heap (an allocation, GC work). A value
// escapes when it might outlive the function: returned by pointer, stored
// in a global, captured by a goroutine, or converted to an interface that
// is passed somewhere the compiler cannot see through.
//
// Ask the compiler directly:
//
//	go build -gcflags=-m ./exercises/<this dir> 2>&1 | grep escapes
//
// The classic hidden cost: a debug log call in a hot path.
//
//	debugf("applied index=%d term=%d", idx, term)
//
// Even when debugging is OFF, the arguments are converted to `any` to build
// the variadic slice BEFORE debugf runs, and because they flow into fmt they
// escape to the heap. Two allocations per call, millions of calls per
// second, for log lines nobody sees. zap and slog go to great lengths to
// avoid exactly this; Kubernetes' klog has V(level).Enabled() for it.
//
// Fix applyBatch so the disabled path allocates nothing.
package trace

import (
	"fmt"
	"io"
)

var (
	debugEnabled = false
	out          io.Writer = io.Discard
)

//go:noinline
func debugf(format string, args ...any) {
	if !debugEnabled {
		return
	}
	fmt.Fprintf(out, format+"\n", args...)
}

// applyBatch applies entries and returns the last index.
func applyBatch(first, n int64, term int64) int64 {
	last := first
	for i := first; i < first+n; i++ {
		last = i
		«if debugEnabled {
			debugf("applied index=%d term=%d", i, term)
		}¦debugf("applied index=%d term=%d", i, term)»
	}
	return last
}
