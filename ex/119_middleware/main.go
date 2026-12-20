// Middleware is a function that wraps a handler:
//
//	type Middleware func(http.Handler) http.Handler
//
// Each one does something before and/or after calling next.ServeHTTP.
// Chain them and you get request IDs, logging, panic recovery, auth,
// metrics, without touching the handlers. Every Go web stack (chi, echo,
// gRPC interceptors in the gRPC chapter) is built on this shape.
//
// To log the status code you must WRAP the ResponseWriter, because
// http.ResponseWriter does not tell you what was written.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

type Middleware func(http.Handler) http.Handler

// statusRecorder remembers the status code the handler wrote.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.«WriteHeader(code)¦???»
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(«rec¦w», r)
		fmt.Printf("log: %s %s -> %d (req %s)\n", r.Method, r.URL.Path, rec.status, w.Header().Get("X-Request-Id"))
	})
}

func requestID(next http.Handler) http.Handler {
	n := 0
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		w.Header().Set("X-Request-Id", fmt.Sprintf("req-%d", n))
		next.ServeHTTP(w, r)
	})
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// chain applies middlewares so the FIRST one listed is the OUTERMOST.
func chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = «mws[i](h)¦???»
	}
	return h
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ok", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "fine") })
	mux.HandleFunc("GET /boom", func(w http.ResponseWriter, r *http.Request) { panic("nil pointer, oops") })

	h := chain(mux, requestID, logging, recoverer)
	for _, p := range []string{"/ok", "/boom", "/missing"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		fmt.Println("client got", rec.Code)
	}
}
