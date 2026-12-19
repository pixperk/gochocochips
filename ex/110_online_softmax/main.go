// FlashAttention (Dao et al., 2022) makes attention fast by never building
// the full n x n score matrix. It walks over keys in BLOCKS and keeps
// running statistics, using the ONLINE SOFTMAX trick (Milakov and
// Gimelshein, 2018). For one query row:
//
//	m   running max of scores seen so far        (starts at -Inf)
//	l   running sum of exp(score - m)             (starts at 0)
//	acc running sum of exp(score - m) * v         (starts at 0)
//
// For each new block with scores s_j:
//	m_new = max(m, max_j s_j)
//	alpha = exp(m - m_new)              rescale what we had so far
//	l     = l*alpha   + sum_j exp(s_j - m_new)
//	acc   = acc*alpha + sum_j exp(s_j - m_new) * v_j
//	m     = m_new
// At the end: output = acc / l. Exactly equal to the naive result, but
// only one block of keys needs to be in fast memory (GPU SRAM) at a time.
package main

import (
	"fmt"
	"math"
)

func naive(scores []float64, values []float64) float64 {
	m := math.Inf(-1)
	for _, s := range scores {
		m = max(m, s)
	}
	num, den := 0.0, 0.0
	for j, s := range scores {
		w := math.Exp(s - m)
		num += w * values[j]
		den += w
	}
	return num / den
}

func online(scores []float64, values []float64, block int) float64 {
	m, l, acc := math.Inf(-1), 0.0, 0.0
	for start := 0; start < len(scores); start += block {
		end := min(start+block, len(scores))
		mNew := m
		for _, s := range scores[start:end] {
			mNew = max(mNew, s)
		}
		alpha := math.Exp(«m - mNew¦???») // exp(-Inf) = 0 on the first block, which is fine
		l *= alpha
		acc «*= alpha¦???»
		for j := start; j < end; j++ {
			w := math.Exp(scores[j] - mNew)
			l += w
			acc += w * values[j]
		}
		m = «mNew¦???»
	}
	return acc / l
}

func main() {
	scores := []float64{2.0, 9.5, -1.0, 4.25, 12.0, 0.5, 7.75, 3.0, 11.0}
	values := []float64{1, -2, 3, 0.5, 4, -1, 2, 6, -3}
	want := naive(scores, values)
	fmt.Printf("naive:          %.10f\n", want)
	for _, b := range []int{1, 2, 4, 9} {
		got := online(scores, values, b)
		fmt.Printf("online block=%d: %.10f equal=%v\n", b, got, math.Abs(got-want) < 1e-12)
	}
}
