// [raft] Step 16: followers redirect writes to the leader, over HTTP.
//
// Exercise 048 did redirects with errors in one process. Over HTTP the
// natural tool is a redirect status. But WHICH one matters:
//
//	302 Found / 303 See Other   clients may (and Go's client does) turn
//	                            a PUT into a GET and drop the body!
//	307 Temporary Redirect      same method, same body, new URL
//	308 Permanent Redirect      same, but "remember this forever"
//
// The leader changes after elections, so it is temporary: 307.
// Go's http.Client follows 307 and re-sends the body when the request was
// built from a bytes/strings reader (it can rewind it via GetBody).
// rqlite, a distributed SQLite built on hashicorp/raft, redirects writes
// to the leader in exactly this way.
package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

type node struct {
	mu       sync.Mutex
	isLeader bool
	leader   string // base URL of the current leader
	data     map[string]string
}

func (n *node) handler(w http.ResponseWriter, r *http.Request) {
	n.mu.Lock()
	leader, isLeader := n.leader, n.isLeader
	n.mu.Unlock()
	if !isLeader {
		http.Redirect(w, r, leader+r.URL.Path, «http.StatusTemporaryRedirect¦http.StatusFound»)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/v1/keys/")
	switch r.Method {
	case http.MethodPut:
		b, _ := io.ReadAll(r.Body)
		n.mu.Lock()
		n.data[key] = string(b)
		n.mu.Unlock()
		fmt.Fprintf(w, "stored %s=%s on leader", key, b)
	case http.MethodGet:
		n.mu.Lock()
		v, ok := n.data[key]
		n.mu.Unlock()
		if !ok {
			http.Error(w, "not found on leader", http.StatusNotFound)
			return
		}
		fmt.Fprint(w, v)
	}
}

func main() {
	leader := &node{isLeader: true, data: map[string]string{}}
	ls := httptest.NewServer(http.HandlerFunc(leader.handler))
	defer ls.Close()
	follower := &node{leader: ls.URL, data: map[string]string{}}
	fs := httptest.NewServer(http.HandlerFunc(follower.handler))
	defer fs.Close()

	// The client talks to the FOLLOWER.
	req, _ := http.NewRequest(http.MethodPut, fs.URL+"/v1/keys/a", «strings.NewReader("chocolate")¦???»)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println(resp.StatusCode, string(b))

	resp, _ = http.Get(fs.URL + "/v1/keys/a")
	b, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Println(resp.StatusCode, strings.TrimSpace(string(b)))
}
