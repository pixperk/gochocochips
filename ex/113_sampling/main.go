// How does a model choose the next token? It outputs logits, and a
// SAMPLER turns them into one choice. The knobs you see in every LLM API:
//
//	temperature T   logits / T before softmax. T < 1 sharpens, T > 1 flattens.
//	top-k           keep only the k most likely tokens
//	top-p (nucleus) keep the smallest set whose probabilities add up to >= p
//	                (Holtzman et al., "The Curious Case of Neural Text
//	                Degeneration", 2019)
//
// After filtering, RENORMALISE so the kept probabilities sum to 1, then
// draw with a uniform random number u in [0, 1): walk the cumulative sum
// until it passes u. We pass u in explicitly so the output is reproducible.
package main

import (
	"fmt"
	"math"
	"slices"
)

type cand struct {
	tok string
	p   float64
}

func probs(vocab []string, logits []float64, temp float64) []cand {
	m := math.Inf(-1)
	for _, l := range logits {
		m = max(m, l/temp)
	}
	out := make([]cand, len(vocab))
	sum := 0.0
	for i, l := range logits {
		out[i] = cand{vocab[i], math.Exp(«l/temp - m¦???»)}
		sum += out[i].p
	}
	for i := range out {
		out[i].p /= sum
	}
	// most likely first; ties by token for determinism
	slices.SortFunc(out, func(a, b cand) int {
		if a.p != b.p {
			if a.p > b.p {
				return -1
			}
			return 1
		}
		return compare(a.tok, b.tok)
	})
	return out
}

func compare(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func topK(c []cand, k int) []cand { return c[:min(k, len(c))] }

func topP(c []cand, p float64) []cand {
	cum := 0.0
	for i, x := range c {
		cum += x.p
		if cum >= p {
			return c[:«i+1¦???»]
		}
	}
	return c
}

func sample(c []cand, u float64) string {
	total := 0.0
	for _, x := range c {
		total += x.p // renormalise over what survived the filters
	}
	cum := 0.0
	for _, x := range c {
		cum += x.p / total
		if «u < cum¦???» {
			return x.tok
		}
	}
	return c[len(c)-1].tok
}

func show(c []cand) string {
	s := ""
	for _, x := range c {
		s += fmt.Sprintf("%s:%.2f ", x.tok, x.p)
	}
	return s
}

func main() {
	vocab := []string{"leader", "follower", "candidate", "banana", "term"}
	logits := []float64{3.0, 2.0, 1.5, -1.0, 0.5}

	for _, t := range []float64{1.0, 0.5, 2.0} {
		fmt.Printf("T=%.1f  %s\n", t, show(probs(vocab, logits, t)))
	}
	p := probs(vocab, logits, 1.0)
	fmt.Println("top-2:   ", show(topK(p, 2)))
	fmt.Println("top-p 0.9:", show(topP(p, 0.9)))
	for _, u := range []float64{0.10, 0.70, 0.95} {
		fmt.Printf("u=%.2f greedy-ish top-2 -> %s | nucleus -> %s\n", u, sample(topK(p, 2), u), sample(topP(p, 0.9), u))
	}
}
