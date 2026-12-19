// Mixture of Experts. Instead of one giant feed-forward layer, have E
// smaller "experts" and a ROUTER that sends each token to only the top-k
// of them (Shazeer et al., "Outrageously Large Neural Networks", 2017;
// Switch Transformer uses k=1, Mixtral uses k=2). More parameters, same
// compute per token.
//
//	router logits for a token -> pick top-2 experts -> softmax over THOSE two
//	output = w1 * expert1(x) + w2 * expert2(x)
//
// Systems twist: experts usually live on different GPUs and have a
// CAPACITY (max tokens per batch). Tokens over capacity are dropped (they
// skip the layer). Here each expert is a goroutine with an inbox channel,
// which is a fair model of expert parallelism.
package main

import (
	"fmt"
	"math"
	"slices"
	"sync"
)

type assignment struct {
	token  int
	weight float64
}

type expert struct {
	id    int
	scale float64 // what this tiny "expert" does: multiply by scale
}

func top2(logits []float64) (int, int) {
	idx := []int{0, 1, 2, 3}
	slices.SortStableFunc(idx, func(a, b int) int {
		switch {
		case logits[a] > logits[b]:
			return -1
		case logits[a] < logits[b]:
			return 1
		}
		return 0
	})
	return idx[0], idx[1]
}

func main() {
	tokens := []float64{1, 2, 3, 4, 5, 6}
	router := [][]float64{ // router logits per token for 4 experts
		{2.0, 1.0, 0.1, 0.0},
		{0.0, 3.0, 2.5, 0.0},
		{2.2, 0.0, 0.0, 2.0},
		{1.0, 1.0, 3.0, 0.5},
		{2.5, 2.4, 0.0, 0.0},
		{0.0, 0.1, 0.2, 4.0},
	}
	experts := []expert{{0, 10}, {1, 100}, {2, 1000}, {3, -1}}
	capacity := 2

	// Route: each token picks its top-2 and softmaxes over just those two.
	queues := make([][]assignment, len(experts))
	dropped := 0
	for t, logits := range router {
		a, b := top2(logits)
		ea, eb := math.Exp(logits[a]), math.Exp(logits[b])
		for _, pick := range []struct {
			e int
			w float64
		}{{a, ea / (ea + eb)}, {b, «eb / (ea + eb)¦???»}} {
			if len(queues[pick.e]) >= «capacity¦???» {
				dropped++
				continue
			}
			queues[pick.e] = append(queues[pick.e], assignment{t, pick.w})
		}
	}

	// Run every expert concurrently; each writes partial outputs it owns.
	partial := make([][]float64, len(experts)) // partial[e][token]
	var wg sync.WaitGroup
	for e, ex := range experts {
		partial[e] = make([]float64, len(tokens))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, as := range queues[e] {
				partial[e][as.token] = as.weight * ex.scale * tokens[as.token]
			}
		}()
	}
	wg.Wait()

	// Combine: sum the expert contributions per token.
	for t := range tokens {
		out := 0.0
		for e := range experts {
			out += «partial[e][t]¦???»
		}
		fmt.Printf("token %d -> %9.3f\n", t, out)
	}
	for e := range experts {
		fmt.Printf("expert %d load: %d\n", e, len(queues[e]))
	}
	fmt.Println("dropped assignments:", dropped)
}
