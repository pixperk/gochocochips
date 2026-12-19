// Byte Pair Encoding, the tokenizer family behind GPT models
// (Sennrich et al., "Neural Machine Translation of Rare Words with
// Subword Units", 2016, adapting a 1994 compression algorithm by Gage).
//
// Training starts from characters and repeatedly MERGES the most frequent
// adjacent pair into a new symbol:
//
//	corpus: "low low lower newest newest"
//	split:  l o w | l o w | l o w e r | n e w e s t | n e w e s t
//	most frequent pair: (l, o) ... merge -> "lo"
//	then (lo, w) -> "low", then (e, s) ... and so on
//
// The learned merge list IS the tokenizer. Encoding new text replays the
// merges in the same order. Ties are broken by picking the smallest pair
// alphabetically, so the result is deterministic.
package main

import (
	"fmt"
	"strings"
)

type pair struct{ a, b string }

func countPairs(words [][]string) map[pair]int {
	counts := map[pair]int{}
	for _, w := range words {
		for i := 0; i+1 < len(w); i++ {
			counts[pair{w[i], w[i+1]}]«++¦???»
		}
	}
	return counts
}

func best(counts map[pair]int) (pair, int) {
	var bp pair
	bc := 0
	for p, c := range counts {
		if c > bc || (c == bc && p.a+" "+p.b < bp.a+" "+bp.b) {
			bp, bc = p, c
		}
	}
	return bp, bc
}

// merge replaces every occurrence of p in w by the joined symbol.
func merge(w []string, p pair) []string {
	var out []string
	for i := 0; i < len(w); i++ {
		if i+1 < len(w) && w[i] == p.a && w[i+1] == p.b {
			out = append(out, «p.a+p.b¦???»)
			i++ // skip the second half of the pair
			continue
		}
		out = append(out, w[i])
	}
	return out
}

func train(corpus string, numMerges int) []pair {
	var words [][]string
	for _, w := range strings.Fields(corpus) {
		words = append(words, strings.Split(w, ""))
	}
	var merges []pair
	for range numMerges {
		p, c := best(countPairs(words))
		if c < 2 {
			break // nothing worth merging
		}
		merges = append(merges, p)
		for i := range words {
			words[i] = «merge(words[i], p)¦???»
		}
	}
	return merges
}

func encode(word string, merges []pair) []string {
	w := strings.Split(word, "")
	for _, m := range merges {
		w = merge(w, m)
	}
	return w
}

func main() {
	merges := train("low low low lower lower newest newest newest widest", 6)
	for i, m := range merges {
		fmt.Printf("merge %d: %s + %s\n", i+1, m.a, m.b)
	}
	for _, w := range []string{"lowest", "newer", "slow"} {
		fmt.Println(w, "->", strings.Join(encode(w, merges), " | "))
	}
}
