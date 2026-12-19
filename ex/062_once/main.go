// sync.Once runs something exactly once, no matter how many goroutines
// race to it. All of them wait until the first call finishes.
// Perfect for lazy initialisation of an expensive client.
//
// Go 1.21 added friendlier helpers:
//
//	getConfig := sync.OnceValue(func() Config { return load() })
//	getConn   := sync.OnceValues(func() (*Conn, error) { return dial() })
//
// Note: with OnceValues, an error is also remembered forever. If you want
// retries after failure, Once is the wrong tool.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var dials atomic.Int32

type Client struct{ endpoint string }

func dial() (*Client, error) {
	dials.Add(1)
	return &Client{endpoint: "https://10.96.0.1:443"}, nil
}

// getClient lazily dials the Kubernetes API, once.
var getClient = sync.«OnceValues(dial)¦???»

type registry struct {
	once  sync.Once
	kinds map[string]bool
}

func (r *registry) Has(kind string) bool {
	r.once.«Do(func() {¦???(func() {»
		r.kinds = map[string]bool{"Pod": true, "Service": true, "StatefulSet": true}
	})
	return r.kinds[kind]
}

func main() {
	var wg sync.WaitGroup
	r := &registry{}
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := getClient()
			if err != nil || c.endpoint == "" {
				panic("bad client")
			}
			r.Has("Pod")
		}()
	}
	wg.Wait()
	fmt.Println("dials:", dials.Load())
	fmt.Println(r.Has("StatefulSet"), r.Has("Deployment"))
}
