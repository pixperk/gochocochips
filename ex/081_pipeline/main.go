// Pattern: the PIPELINE. From Sameer Ajmani's Go blog post
// "Go Concurrency Patterns: Pipelines and cancellation" (2014).
//
// A pipeline is a series of stages connected by channels. Each stage:
//   * receives values from an inbound channel
//   * does some work
//   * sends values on an outbound channel
//   * closes its outbound channel when the inbound one is drained
//
//	gen(2, 3) -> sq -> sq -> print
//
// Stages compose because they all speak <-chan T.
// Ours parses raw log lines, filters errors, and extracts the component.
package main

import (
	"fmt"
	"strings"
)

func lines(text string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, l := range strings.Split(text, "\n") {
			out <- l
		}
	}()
	return out
}

func onlyErrors(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		«defer close(out)¦// ???»
		for l := range in {
			if strings.Contains(l, "level=error") {
				out <- l
			}
		}
	}()
	return out
}

func component(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for l := range in {
			for _, f := range strings.Fields(l) {
				if c, ok := strings.CutPrefix(f, "component="); ok {
					out <- c
				}
			}
		}
	}()
	return out
}

const logs = `level=info component=raft msg="became leader"
level=error component=wal msg="fsync took 1.2s"
level=warn component=grpc msg="slow client"
level=error component=raft msg="lost quorum"
level=error component=mvcc msg="compaction failed"`

func main() {
	for c := range «component(onlyErrors(lines(logs)))¦component(lines(logs))» {
		fmt.Println("error in", c)
	}
}
