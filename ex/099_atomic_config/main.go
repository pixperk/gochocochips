// Hot config reload without locks on the read path. Readers are hot
// (every request), writers are rare (a SIGHUP, a ConfigMap change).
// Copy-on-write with atomic.Pointer:
//
//	var cfg atomic.Pointer[Config]
//	cfg.Load()                 // readers: one atomic load, no lock
//	newCfg := *old; ...edit...; cfg.Store(&newCfg)   // writers: build a NEW value
//
// The golden rule: NEVER mutate a Config after publishing it. Readers may
// be holding the old pointer. Treat published values as immutable.
// Envoy, Caddy and CoreDNS reload config with this same "swap a snapshot"
// idea.
package main

import (
	"fmt"
	"maps"
	"sync"
	"sync/atomic"
	"time"
)

type Config struct {
	RateLimit int
	Backends  map[string]string
}

type Server struct {
	cfg atomic.Pointer[Config]
}

func (s *Server) handle() int {
	c := s.cfg.«Load()¦???»
	return c.RateLimit + len(c.Backends)
}

// reload publishes a modified COPY. It must not touch the old config.
func (s *Server) reload(rate int, addBackend string) {
	old := s.cfg.Load()
	next := &Config{RateLimit: rate, Backends: «maps.Clone(old.Backends)¦old.Backends»}
	next.Backends[addBackend] = "10.0.0.9:8080"
	s.cfg.«Store(next)¦???»
}

func main() {
	s := &Server{}
	first := &Config{RateLimit: 100, Backends: map[string]string{"a": "10.0.0.1:8080"}}
	s.cfg.Store(first)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					s.handle()
				}
			}
		}()
	}
	for i := 1; i <= 3; i++ {
		s.reload(100*(i+1), fmt.Sprint("b", i))
		time.Sleep(2 * time.Millisecond)
	}
	close(stop)
	wg.Wait()
	c := s.cfg.Load()
	fmt.Println(c.RateLimit, len(c.Backends))
	fmt.Println("first config untouched:", len(first.Backends) == 1)
}
