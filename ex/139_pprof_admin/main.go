// pprof tells you where your program spends CPU and memory. Two ways in:
//
//	import _ "net/http/pprof"   handlers on http.DefaultServeMux under /debug/pprof/
//	go tool pprof http://localhost:6060/debug/pprof/profile?seconds=10
//
//	pprof.StartCPUProfile(w) ... pprof.StopCPUProfile()   from code, e.g. in tests
//	go test -cpuprofile cpu.out -bench .                  from benchmarks
//
// The SECURITY trap: that blank import silently registers profiling (and
// goroutine dumps, and heap contents) on the DEFAULT mux. If your public
// server uses http.DefaultServeMux, the whole internet can profile you and
// read memory. This has leaked secrets in real deployments.
//
// The rule: public traffic on your OWN mux; pprof on a separate admin mux
// bound to localhost or an internal port (Kubernetes components put it on a
// separate, authenticated port).
package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/pprof"
	runtimepprof "runtime/pprof"
)

func publicHandler() http.Handler {
	mux := «http.NewServeMux()¦http.DefaultServeMux»
	mux.HandleFunc("GET /v1/keys/{key}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "value of "+r.PathValue("key"))
	})
	return mux
}

func adminHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", «pprof.Index¦???»)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/heap", pprof.Handler("heap").ServeHTTP)
	return mux
}

func status(h http.Handler, path string) int {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec.Code
}

func busy() int {
	s := 0
	for i := range 20_000_000 {
		s += i % 7
	}
	return s
}

func main() {
	pub, admin := publicHandler(), adminHandler()
	fmt.Println("public  /v1/keys/a    ", status(pub, "/v1/keys/a"))
	fmt.Println("public  /debug/pprof/ ", status(pub, "/debug/pprof/"))
	fmt.Println("admin   /debug/pprof/ ", status(admin, "/debug/pprof/"))
	fmt.Println("admin   heap profile  ", status(admin, "/debug/pprof/heap"))

	// Profiling from code: capture a CPU profile of busy().
	var buf bytes.Buffer
	if err := runtimepprof.«StartCPUProfile(&buf)¦???»; err != nil {
		panic(err)
	}
	busy()
	runtimepprof.StopCPUProfile()
	fmt.Println("captured a CPU profile:", buf.Len() > 0)
}
