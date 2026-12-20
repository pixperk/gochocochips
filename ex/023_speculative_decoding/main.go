// Speculative decoding (Leviathan et al., 2023; Chen et al., 2023).
//
// Big models are slow per token, small models are fast but worse. Let a
// small DRAFT model guess k tokens ahead, then let the big TARGET model
// check all k in ONE forward pass (checking is parallel, generating is
// not). Keep the longest prefix the target agrees with, plus the target's
// own token at the first disagreement. You never output anything the big
// model would not have produced (this is the greedy variant; the papers
// also give an exact version for sampling).
//
//	draft proposes: the  cat  sat  on   a
//	target says:    the  cat  sat  in   ...
//	accept "the cat sat", then emit the target's "in"  -> 4 tokens for 1 big pass
//
// Each round always makes progress (at least the target's own token).
package main

import (
	"fmt"
	"strings"
)

// The "models" here are just lookup tables: given the text so far, the next token.
var target = strings.Fields("raft keeps a replicated log consistent across a cluster of servers")
var draftGuess = strings.Fields("raft keeps a replicated log consistent between all cluster of servers")

func targetNext(pos int) string { return target[pos] }
func draftNext(pos int) string {
	if pos < len(draftGuess) {
		return draftGuess[pos]
	}
	return "?"
}

func main() {
	const k = 4
	var out []string
	rounds := 0
	for len(out) < len(target) {
		rounds++
		pos := len(out)
		// 1. draft k tokens cheaply
		var proposal []string
		for i := 0; i < k && pos+i < len(target); i++ {
			proposal = append(proposal, draftNext(pos+i))
		}
		// 2. verify them all with one target pass
		accepted := 0
		for i, tok := range proposal {
			if tok != «targetNext(pos+i)¦???» {
				break
			}
			accepted++
		}
		out = append(out, proposal[:accepted]...)
		// 3. the target's own token at the first mismatch is free
		if len(out) < len(target) && «accepted < len(proposal)¦???» {
			out = append(out, targetNext(len(out)))
		}
		fmt.Printf("round %d: accepted %d/%d -> %s\n", rounds, accepted, len(proposal), strings.Join(out[pos:], " "))
	}
	fmt.Println(strings.Join(out, " "))
	fmt.Printf("%d tokens in %d target passes (plain decoding needs %d)\n", len(out), rounds, len(target))
}
