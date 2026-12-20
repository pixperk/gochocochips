// [raft] Step 4: reconciling logs with AppendEntries.
//
// The leader sends a follower: "here are entries starting after index
// prevIndex, and my entry at prevIndex has term prevTerm".
// The follower (Raft paper, Figure 2, AppendEntries receiver rules):
//
//  2. If my log has no entry at prevIndex with term prevTerm: reply false.
//  3. If an existing entry conflicts with a new one (same index,
//     different term): delete it AND everything after it.
//  4. Append any new entries not already in the log.
//
// Careful with rule 3: only truncate on a real CONFLICT. If the leader
// sends entries we already have (a delayed, duplicate RPC), truncating
// would throw away entries that came after them. That bug has bitten
// many student implementations.
package main

import "fmt"

type Entry struct {
	Term int
	Cmd  string
}

// appendEntries mutates log (which has a dummy at index 0) and returns
// the new log and whether the request was accepted.
func appendEntries(log []Entry, prevIndex, prevTerm int, entries []Entry) ([]Entry, bool) {
	// Rule 2: consistency check.
	if prevIndex >= len(log) || log[prevIndex].Term != prevTerm {
		return log, false
	}
	for i, e := range entries {
		idx := prevIndex + 1 + i
		if idx < len(log) {
			if log[idx].Term == e.Term {
				continue // already have it
			}
			log = «log[:idx]¦???» // rule 3: conflict, drop this and everything after
		}
		// Rule 4: append the rest in one go.
		log = append(log, «entries[i:]...¦???»)
		break
	}
	return log, true
}

func show(log []Entry) string {
	s := ""
	for i, e := range log[1:] {
		s += fmt.Sprintf("%d:%d%s ", i+1, e.Term, e.Cmd)
	}
	return s
}

func main() {
	base := []Entry{{0, ""}, {1, "a"}, {1, "b"}, {2, "c"}}

	l, ok := appendEntries(clone(base), 3, 2, []Entry{{2, "d"}, {3, "e"}})
	fmt.Println(ok, show(l))

	l, ok = appendEntries(clone(base), 5, 2, []Entry{{3, "x"}})
	fmt.Println(ok, show(l)) // gap: reject

	l, ok = appendEntries(clone(base), 1, 1, []Entry{{1, "b"}, {4, "z"}})
	fmt.Println(ok, show(l)) // conflict at 3: c is replaced

	l, ok = appendEntries(clone(base), 0, 0, []Entry{{1, "a"}})
	fmt.Println(ok, show(l)) // stale duplicate: must NOT truncate b and c
}

func clone(e []Entry) []Entry { return append([]Entry(nil), e...) }
