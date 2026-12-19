// The default http.Client has NO timeout. A hung server hangs you forever.
// Production rules:
//   * set Client.Timeout, or better, a context deadline per request
//     (http.NewRequestWithContext)
//   * ALWAYS close resp.Body, even if you do not read it, or the
//     connection cannot be reused (and you leak file descriptors)
//   * a non-2xx status is NOT an error to net/http; check resp.StatusCode
//
// httptest.NewServer starts a real server on a random localhost port.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

func fetch(ctx context.Context, c *http.Client, url string) (string, error) {
	req, err := http.«NewRequestWithContext(ctx, http.MethodGet, url, nil)¦NewRequest(http.MethodGet, url, nil)»
	if err != nil {
		return "", err
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", fmt.Errorf("get %s: %w", req.URL.Path, err)
	}
	«defer resp.Body.Close()¦// ???»
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get %s: unexpected status %s", req.URL.Path, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return string(b), err
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/fast":
			fmt.Fprint(w, "leader=n3")
		case "/slow":
			select {
			case <-time.After(2 * time.Second):
			case <-r.Context().Done(): // the client gave up, so do we
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &http.Client{Timeout: 5 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	fmt.Println(fetch(ctx, client, srv.URL+"/fast"))
	_, err := fetch(ctx, client, srv.URL+"/missing")
	fmt.Println(err)
	start := time.Now()
	_, err = fetch(ctx, client, srv.URL+"/slow")
	fmt.Println("deadline hit:", errors.Is(err, context.DeadlineExceeded), "fast:", time.Since(start) < time.Second)
}
