// Kubernetes asks your pod two different questions:
//
//	liveness   /livez   "are you stuck?"   failing restarts the container
//	readiness  /readyz  "send me traffic?" failing removes you from Service endpoints
//
// Never make liveness depend on a database: if the DB blips, Kubernetes
// restarts every replica at once and makes it worse.
//
// On shutdown Kubernetes sends SIGTERM, then SIGKILL after
// terminationGracePeriodSeconds (30s by default). The polite sequence:
//  1. catch SIGTERM with signal.NotifyContext
//  2. start failing /readyz so new traffic stops arriving
//  3. wait a moment for endpoints to update
//  4. http.Server.Shutdown to drain in-flight requests (exercise 117)
//
// We deliver the signal to ourselves so the demo runs on its own.
// (os.Interrupt is used because it works everywhere; in a pod it is SIGTERM.)
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"sync/atomic"
	"time"
)

type server struct {
	ready atomic.Bool
}

func (s *server) livez(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }

func (s *server) readyz(w http.ResponseWriter, r *http.Request) {
	if !s.ready.«Load()¦???» {
		w.WriteHeader(«http.StatusServiceUnavailable¦???»)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func probe(h http.Handler, path string) int {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec.Code
}

func main() {
	s := &server{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livez", s.livez)
	mux.HandleFunc("GET /readyz", s.readyz)

	fmt.Println("booting: live", probe(mux, "/livez"), "ready", probe(mux, "/readyz"))
	s.ready.Store(true) // joined the raft cluster, caught up on the log
	fmt.Println("joined:  live", probe(mux, "/livez"), "ready", probe(mux, "/readyz"))

	ctx, stop := signal.«NotifyContext(context.Background(), os.Interrupt)¦???»
	defer stop()
	go func() {
		time.Sleep(20 * time.Millisecond)
		p, _ := os.FindProcess(os.Getpid())
		p.Signal(os.Interrupt) // "kubectl delete pod"
	}()

	<-ctx.Done()
	fmt.Println("signal received:", ctx.Err())
	«s.ready.Store(false)¦// ???»
	fmt.Println("draining: live", probe(mux, "/livez"), "ready", probe(mux, "/readyz"))
	time.Sleep(10 * time.Millisecond) // real services wait a few seconds here
	fmt.Println("shut down cleanly")
}
