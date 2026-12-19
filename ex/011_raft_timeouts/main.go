// [raft] Step 2: randomized election timeouts.
//
// If a follower hears nothing from a leader for a while, it starts an
// election. If every follower used the SAME timeout they would all
// become candidates at once, split the vote, and try again forever.
// Raft's fix is beautifully simple: each server picks a RANDOM timeout,
// for example between 150ms and 300ms. Usually one wakes up first and wins.
//
// We want reproducible output, so instead of math/rand we write our own
// tiny random number generator: xorshift64 (George Marsaglia, 2003).
// It is three shifts and three XORs. You get to practise Go's bit
// operators:
//
//	x << n   shift left       x >> n   shift right
//	x ^ y    XOR              x & y    AND        x | y   OR
//	x % y    remainder        x &^ y   AND NOT (bit clear, Go special!)
package main

import (
	"fmt"
	"time"
)

type xorshift uint64

func (x *xorshift) next() uint64 {
	v := uint64(*x)
	v ^= v << 13
	v «^=¦???» v >> 7
	v ^= v << 17
	*x = xorshift(v)
	return v
}

// electionTimeout returns a duration in [base, 2*base).
func electionTimeout(rng *xorshift, base time.Duration) time.Duration {
	jitter := time.Duration(rng.next() «%¦???» uint64(base))
	return base + jitter
}

func main() {
	base := 150 * time.Millisecond
	for id := 1; id <= 5; id++ {
		rng := xorshift(id * 2654435761) // a different seed per server
		t := electionTimeout(&rng, base).Round(time.Millisecond)
		fmt.Printf("node-%d election timeout %v\n", id, t)
	}

	// Bonus: flags in a bitmask, a pattern you will see in syscall and k8s code.
	const (
		FlagVoted = 1 << iota
		FlagLeaderKnown
		FlagSnapshotting
	)
	flags := FlagVoted | FlagSnapshotting
	flags = flags «&^¦???» FlagSnapshotting // clear the snapshot bit
	fmt.Println("voted:", flags&FlagVoted != 0, "snapshotting:", flags&FlagSnapshotting != 0)
}
