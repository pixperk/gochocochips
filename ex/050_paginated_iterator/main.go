// Iterators shine when they hide paging. The Kubernetes API returns big
// lists in chunks: you pass limit=N and get back a continue token; you
// keep calling until the token is empty. Every client re-implements that
// loop. Wrap it once as an iter.Seq2[Item, error] and callers just range.
//
// Convention for fallible iterators: yield (item, nil) for values and
// (zero, err) once on failure, then stop.
package main

import (
	"errors"
	"fmt"
	"iter"
	"strconv"
)

type page struct {
	items    []string
	next     string // empty means last page
}

// fakeAPI serves pods in chunks of `limit`, and fails if asked for page 3 of "flaky".
func fakeAPI(ns, token string, limit int) (page, error) {
	all := []string{"api-1", "api-2", "db-0", "db-1", "cache-0", "worker-1", "worker-2"}
	start, _ := strconv.Atoi(token)
	if ns == "flaky" && start >= 2*limit {
		return page{}, errors.New("etcdserver: request timed out")
	}
	end := min(start+limit, len(all))
	p := page{items: all[start:end]}
	if end < len(all) {
		p.next = strconv.Itoa(end)
	}
	return p, nil
}

func ListPods(ns string, limit int) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		token := ""
		for {
			p, err := fakeAPI(ns, token, limit)
			if err != nil {
				yield("", err)
				return
			}
			for _, it := range p.items {
				if «!yield(it, nil)¦???» {
					return
				}
			}
			if «p.next == ""¦???» {
				return
			}
			token = p.next
		}
	}
}

func main() {
	for pod, err := range ListPods("default", 3) {
		if err != nil {
			fmt.Println("error:", err)
			break
		}
		fmt.Print(pod, " ")
	}
	fmt.Println()

	n := 0
	for pod, err := range ListPods("flaky", 2) {
		if err != nil {
			fmt.Println("\nerror after", n, "pods:", err)
			break
		}
		n++
		fmt.Print(pod, " ")
	}

	// Stop early: only fetches the pages it needs.
	for pod := range ListPods("default", 2) {
		if pod == "db-0" {
			fmt.Println("found db-0")
			break
		}
	}
}
