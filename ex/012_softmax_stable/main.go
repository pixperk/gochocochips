// Loops and functions meet machine learning. Every language model ends
// with this function, and you can write it with what you know now.
//
// softmax turns a vector of scores (logits) into probabilities:
//
//	softmax(x)_i = exp(x_i) / sum_j exp(x_j)
//
// Done naively it explodes: exp(1000) is +Inf in float64, and Inf/Inf
// is NaN. Every real implementation (PyTorch, the CUDA kernels in
// FlashAttention, llama.cpp) subtracts the max first. Mathematically it
// cancels out:
//
//	exp(x_i - m) / sum_j exp(x_j - m)  ==  exp(x_i) / sum_j exp(x_j)
//
// but now the biggest exponent is exp(0) = 1, so nothing overflows.
// Worked example with x = [1000, 1001, 1002], m = 1002:
//	exp(-2)=0.135, exp(-1)=0.368, exp(0)=1, sum=1.503 -> [0.090 0.245 0.665]
package main

import (
	"fmt"
	"math"
)

func naiveSoftmax(x []float64) []float64 {
	out := make([]float64, len(x))
	sum := 0.0
	for i, v := range x {
		out[i] = math.Exp(v)
		sum += out[i]
	}
	for i := range out {
		out[i] /= sum
	}
	return out
}

func softmax(x []float64) []float64 {
	m := math.Inf(-1)
	for _, v := range x {
		m = «max(m, v)¦???»
	}
	out := make([]float64, len(x))
	sum := 0.0
	for i, v := range x {
		out[i] = math.Exp(«v - m¦v»)
		sum += out[i]
	}
	for i := range out {
		out[i] /= «sum¦???»
	}
	return out
}

func show(p []float64) string {
	s := "["
	for i, v := range p {
		if i > 0 {
			s += " "
		}
		s += fmt.Sprintf("%.3f", v)
	}
	return s + "]"
}

func main() {
	small := []float64{1, 2, 3}
	big := []float64{1000, 1001, 1002}
	fmt.Println("naive small:", show(naiveSoftmax(small)))
	fmt.Println("naive big:  ", show(naiveSoftmax(big)))
	fmt.Println("stable small:", show(softmax(small)))
	fmt.Println("stable big:  ", show(softmax(big)))

	total := 0.0
	for _, p := range softmax([]float64{-50, 0, 3.5, 700}) {
		total += p
	}
	fmt.Printf("sums to one: %.6f\n", total)
}
