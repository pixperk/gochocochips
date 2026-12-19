// Hardening an HTTP server takes a handful of lines, and linters like
// gosec flag servers that skip them:
//
//	&http.Server{
//	    ReadHeaderTimeout: 5 * time.Second,  // Slowloris: clients that send
//	    ReadTimeout:       30 * time.Second, // headers one byte per minute
//	    WriteTimeout:      30 * time.Second, // tie up connections forever
//	    IdleTimeout:       2 * time.Minute,
//	    MaxHeaderBytes:    1 << 16,
//	}
//
// Session cookies need flags:
//	HttpOnly   JavaScript cannot read it (limits XSS damage)
//	Secure     only sent over HTTPS
//	SameSite   Lax or Strict, not sent on cross-site POSTs (CSRF defence)
//
// And a few response headers are cheap insurance.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		h.Set("Content-Security-Policy", "default-src 'self'")
		next.ServeHTTP(w, r)
	})
}

func login(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "opaque-random-token",
		Path:     "/",
		«HttpOnly: true,¦HttpOnly: false,»
		«Secure:   true,¦Secure:   false,»
		SameSite: «http.SameSiteLaxMode¦http.SameSiteNoneMode»,
		MaxAge:   3600,
	})
	fmt.Fprint(w, "welcome")
}

func newServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: «5 * time.Second¦0»,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
}

func main() {
	srv := newServer(securityHeaders(http.HandlerFunc(login)))
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, httptest.NewRequest("POST", "/login", nil))
	fmt.Println("Set-Cookie:", rec.Header().Get("Set-Cookie"))
	fmt.Println("nosniff:", rec.Header().Get("X-Content-Type-Options"))
	fmt.Println("frames:", rec.Header().Get("X-Frame-Options"))
	fmt.Println("slowloris protected:", srv.ReadHeaderTimeout > 0)
}
