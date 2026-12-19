// [raft] Step 8: when is an entry committed?
//
// The leader tracks matchIndex[peer]: the highest log index known to be
// replicated on that peer (its own is its last index). An index N is
// committed once a MAJORITY has matchIndex >= N, AND log[N] is from the
// leader's current term (Raft paper, section 5.4.2, the subtle rule
// illustrated by Figure 8: leaders never commit old-term entries by
// counting replicas).
//
// etcd computes the committed index like this (quorum/majority.go):
// sort the match indexes in descending order and take the one at
// position n/2. Everything at or below it is on a majority.
//
//	match: [9 7 7 5 2]   n=5  -> sorted desc, position 2 -> 7
//
// Write it generically so it works for uint64 indexes (etcd) and int (us).
package main

import (
	"cmp"
	"fmt"
	"slices"
)

// QuorumIndex returns the largest value that at least a majority of vals
// are greater than or equal to.
func QuorumIndex[T cmp.Ordered](vals []T) T {
	s := slices.Clone(vals) // never reorder the caller's slice
	slices.SortFunc(s, func(a, b T) int { return «cmp.Compare(b, a)¦???» }) // descending
	return s[«len(s)/2¦???»]
}

// advanceCommit applies the current-term rule on top of QuorumIndex.
func advanceCommit(match []int, logTerms []int, currentTerm, commit int) int {
	n := QuorumIndex(match)
	if n > commit && logTerms[n] «==¦???» currentTerm {
		return n
	}
	return commit
}

func main() {
	fmt.Println(QuorumIndex([]int{9, 7, 7, 5, 2}))
	fmt.Println(QuorumIndex([]uint64{3, 3, 1}))
	fmt.Println(QuorumIndex([]int{10, 1, 1}))
	fmt.Println(QuorumIndex([]int{4, 8, 6, 2}))

	// logTerms[i] is the term of entry i (index 0 is the dummy).
	logTerms := []int{0, 1, 1, 2, 4, 4}
	match := []int{5, 3, 5}
	orig := slices.Clone(match)
	fmt.Println("commit:", advanceCommit(match, logTerms, 4, 0))
	fmt.Println("caller slice untouched:", slices.Equal(match, orig))
	// Figure 8: index 3 (term 2) is on a majority, but we are in term 4.
	fmt.Println("commit:", advanceCommit([]int{3, 3, 1}, logTerms, 4, 1))
}
