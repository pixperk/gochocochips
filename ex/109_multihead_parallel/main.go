// Multi-head attention splits the model dimension into H heads that attend
// INDEPENDENTLY, then concatenates their outputs. Independent work is
// exactly what goroutines are for. (On a GPU, heads run in parallel
// thread blocks; on a CPU inference engine like llama.cpp, threads split
// the work similarly.)
//
//	d_model = 4, H = 2  ->  head h uses columns [h*2, h*2+2)
//
// Each head writes its own slice of the output, so goroutines never touch
// the same memory, no mutex needed. A WaitGroup joins them.
package main

import (
	"fmt"
	"math"
	"sync"
)

type Matrix [][]float64

func cols(m Matrix, lo, hi int) Matrix {
	out := make(Matrix, len(m))
	for i, row := range m {
		out[i] = row[lo:hi]
	}
	return out
}

func head(Q, K, V Matrix) Matrix {
	n, d := len(Q), len(Q[0])
	out := make(Matrix, n)
	for i := range n {
		scores := make([]float64, n)
		m := math.Inf(-1)
		for j := 0; j <= i; j++ { // causal
			s := 0.0
			for c := range d {
				s += Q[i][c] * K[j][c]
			}
			scores[j] = s / math.Sqrt(float64(d))
			m = max(m, scores[j])
		}
		sum := 0.0
		for j := 0; j <= i; j++ {
			scores[j] = math.Exp(scores[j] - m)
			sum += scores[j]
		}
		out[i] = make([]float64, d)
		for j := 0; j <= i; j++ {
			for c := range d {
				out[i][c] += scores[j] / sum * V[j][c]
			}
		}
	}
	return out
}

func multiHead(Q, K, V Matrix, heads int) Matrix {
	n, dModel := len(Q), len(Q[0])
	dHead := dModel / heads
	out := make(Matrix, n)
	for i := range out {
		out[i] = make([]float64, dModel)
	}
	var wg sync.WaitGroup
	for h := range heads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lo, hi := h*dHead, (h+1)*dHead
			res := head(cols(Q, lo, hi), cols(K, lo, hi), «cols(V, lo, hi)¦???»)
			for i := range n {
				copy(out[i][«lo:hi¦???»], res[i]) // each head owns its own columns
			}
		}()
	}
	«wg.Wait()¦// ???»
	return out
}

func main() {
	X := Matrix{{1, 0, 0.5, -1}, {0, 1, 1, 0}, {1, 1, -0.5, 2}}
	for _, row := range multiHead(X, X, X, 2) {
		for _, v := range row {
			fmt.Printf("%6.3f ", v)
		}
		fmt.Println()
	}
}
