// "Attention Is All You Need" (Vaswani et al., 2017), the equation every
// LLM runs billions of times:
//
//	Attention(Q, K, V) = softmax(Q K^T / sqrt(d)) V
//
// For each query row q_i:
//  1. score it against every key:     s_ij = (q_i . k_j) / sqrt(d)
//  2. CAUSAL MASK: a token may not look at the future, so for j > i the
//     score is -Inf (softmax turns that into probability 0)
//  3. weights w_i = softmax(s_i)
//  4. output o_i = sum_j w_ij * v_j     (a weighted average of the values)
//
// Dividing by sqrt(d) keeps dot products from growing with dimension and
// pushing softmax into a one-hot corner where gradients vanish.
// Shapes here: 4 tokens, d = 2. Plain [][]float64, no libraries.
package main

import (
	"fmt"
	"math"
)

type Matrix [][]float64

func dot(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

func softmax(x []float64) []float64 {
	m := math.Inf(-1)
	for _, v := range x {
		m = max(m, v)
	}
	out := make([]float64, len(x))
	sum := 0.0
	for i, v := range x {
		out[i] = math.Exp(v - m)
		sum += out[i]
	}
	for i := range out {
		out[i] /= sum
	}
	return out
}

func attention(Q, K, V Matrix, causal bool) (Matrix, Matrix) {
	n, d := len(Q), len(Q[0])
	scale := 1 / math.Sqrt(float64(d))
	weights := make(Matrix, n)
	out := make(Matrix, n)
	for i := range n {
		scores := make([]float64, len(K))
		for j := range K {
			if causal && «j > i¦???» {
				scores[j] = math.Inf(-1)
				continue
			}
			scores[j] = «dot(Q[i], K[j]) * scale¦???»
		}
		weights[i] = softmax(scores)
		out[i] = make([]float64, len(V[0]))
		for j := range V {
			for c := range V[j] {
				out[i][c] += «weights[i][j] * V[j][c]¦???»
			}
		}
	}
	return out, weights
}

func show(m Matrix) {
	for _, row := range m {
		for _, v := range row {
			fmt.Printf("%6.3f ", v)
		}
		fmt.Println()
	}
}

func main() {
	// Token embeddings already projected into queries, keys and values.
	Q := Matrix{{1, 0}, {0, 1}, {1, 1}, {0.5, -1}}
	K := Matrix{{1, 0}, {0, 1}, {1, 1}, {-1, 0}}
	V := Matrix{{1, 0}, {0, 2}, {3, 3}, {-1, 1}}

	out, w := attention(Q, K, V, true)
	fmt.Println("causal attention weights:")
	show(w)
	fmt.Println("outputs:")
	show(out)
}
