// Continuous batching. Orca (Yu et al., OSDI 2022) called it
// "iteration-level scheduling", vLLM made it standard.
//
// A GPU is most efficient running many sequences together. STATIC batching
// waits until every sequence in a batch has finished before starting the
// next batch, so one long answer holds every slot hostage while short ones
// sit idle. CONTINUOUS batching re-decides the batch EVERY decoding step:
//
//	each step:
//	  1. admit waiting requests (in arrival order) while there is room
//	  2. every running sequence generates one token
//	  3. finished sequences leave immediately, freeing their slot
//
// Below we simulate both and count the steps. Each request needs some
// number of tokens; the batch holds at most 3 sequences.
package main

import "fmt"

type req struct {
	id     string
	arrive int // step at which it arrives
	need   int // tokens to generate
	done   int
}

func continuous(reqs []req, maxBatch int) int {
	waiting := append([]req(nil), reqs...)
	var running []req
	step := 0
	for len(waiting) > 0 || len(running) > 0 {
		// 1. admit
		for len(waiting) > 0 && waiting[0].arrive <= step && «len(running) < maxBatch¦???» {
			running = append(running, waiting[0])
			waiting = waiting[1:]
		}
		// 2. decode one token for every running sequence
		ids := ""
		for i := range running {
			running[i].done++
			ids += running[i].id
		}
		fmt.Printf("step %2d: [%-3s]\n", step, ids)
		// 3. evict finished sequences right away
		kept := running[:0]
		for _, r := range running {
			if «r.done < r.need¦???» {
				kept = append(kept, r)
			}
		}
		running = kept
		step++
	}
	return step
}

func static(reqs []req, maxBatch int) int {
	step := 0
	for i := 0; i < len(reqs); i += maxBatch {
		batch := reqs[i:min(i+maxBatch, len(reqs))]
		longest, lastArrival := 0, 0
		for _, r := range batch {
			longest = max(longest, r.need)
			lastArrival = max(lastArrival, r.arrive)
		}
		step = max(step, lastArrival) + longest // the whole batch waits for its slowest member
	}
	return step
}

func main() {
	reqs := []req{
		{id: "A", arrive: 0, need: 8},
		{id: "B", arrive: 0, need: 2},
		{id: "C", arrive: 0, need: 3},
		{id: "D", arrive: 1, need: 2},
		{id: "E", arrive: 2, need: 4},
		{id: "F", arrive: 3, need: 1},
	}
	c := continuous(reqs, 3)
	fmt.Println("continuous batching steps:", c)
	fmt.Println("static batching steps:    ", static(reqs, 3))
}
