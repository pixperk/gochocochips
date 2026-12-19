// net/http is production grade out of the box. Since Go 1.22 the standard
// ServeMux understands methods and path wildcards, so many services no
// longer need a router library:
//
//	mux.HandleFunc("GET /v1/keys/{key}", getKey)     // r.PathValue("key")
//	mux.HandleFunc("PUT /v1/keys/{key}", putKey)
//	mux.HandleFunc("GET /v1/files/{path...}", f)     // {name...} matches the rest
//
// A wrong method gets 405 Method Not Allowed (with an Allow header) for
// free, an unknown path gets 404.
//
// We drive the handler with httptest.NewRecorder, no network needed.
// That is also how you unit test handlers.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

type store struct {
	mu   sync.RWMutex
	data map[string]string
}

func (s *store) get(w http.ResponseWriter, r *http.Request) {
	key := r.«PathValue("key")¦???»
	s.mu.RLock()
	v, ok := s.data[key]
	s.mu.RUnlock()
	if !ok {
		http.Error(w, "key not found", http.StatusNotFound)
		return
	}
	fmt.Fprint(w, v)
}

func (s *store) put(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	s.data[r.PathValue("key")] = string(body)
	s.mu.Unlock()
	w.WriteHeader(«http.StatusNoContent¦???») // 204: success, nothing to say
}

func routes(s *store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(«"GET /v1/keys/{key}"¦"???"», s.get)
	mux.HandleFunc("PUT /v1/keys/{key}", s.put)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "ok") })
	return mux
}

func do(h http.Handler, method, path, body string) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	fmt.Printf("%-6s %-16s -> %d %q allow=%q\n", method, path, rec.Code, strings.TrimSpace(rec.Body.String()), rec.Header().Get("Allow"))
}

func main() {
	h := routes(&store{data: map[string]string{}})
	do(h, "GET", "/healthz", "")
	do(h, "GET", "/v1/keys/a", "")
	do(h, "PUT", "/v1/keys/a", "chocolate")
	do(h, "GET", "/v1/keys/a", "")
	do(h, "DELETE", "/v1/keys/a", "")
	do(h, "GET", "/v1/nope", "")
}
