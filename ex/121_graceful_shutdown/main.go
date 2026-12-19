// Graceful shutdown: on SIGTERM (Kubernetes sends it before killing a pod),
// stop accepting new connections, let in-flight requests finish, then exit.
//
//	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
//	defer stop()
//	go srv.ListenAndServe()        // returns http.ErrServerClosed after Shutdown
//	<-ctx.Done()
//	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
//	defer cancel()
//	srv.Shutdown(shutdownCtx)      // waits for active requests, up to the deadline
//
// Here we simulate the signal so the program is deterministic: a request
// is in flight when shutdown begins, and it must still complete.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

func main() {
	started := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/snapshot", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(100 * time.Millisecond) // a slow request in flight
		fmt.Fprint(w, "snapshot complete")
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	result := make(chan string, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/snapshot")
		if err != nil {
			result <- "client error: " + err.Error()
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		result <- string(b)
	}()

	<-started
	fmt.Println("SIGTERM received, shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.«Shutdown(ctx)¦Close()»; err != nil {
		fmt.Println("shutdown error:", err)
	}
	fmt.Println("in-flight request got:", <-result)

	err = <-serveErr
	fmt.Println("Serve returned ErrServerClosed:", errors.Is(err, «http.ErrServerClosed¦???»))

	_, err = http.Get("http://" + ln.Addr().String() + "/snapshot")
	fmt.Println("new connections refused:", err != nil)
}
