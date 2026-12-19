«package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Item is one versioned key.
type Item struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Version int64  `json:"version"`
}

type server struct {
	mu   sync.Mutex
	data map[string]Item
}

// NewServer returns the chocodb HTTP API.
func NewServer() http.Handler {
	s := &server{data: map[string]Item{}}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /v1/keys/{key}", s.put)
	mux.HandleFunc("GET /v1/keys/{key}", s.get)
	mux.HandleFunc("DELETE /v1/keys/{key}", s.del)
	mux.HandleFunc("GET /v1/keys", s.list)
	return mux
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (s *server) put(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var body struct {
		Value string `json:"value"`
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeErr(w, http.StatusRequestEntityTooLarge, "body too large")
			return
		}
		writeErr(w, http.StatusBadRequest, "invalid body: "+err.Error())
		return
	}
	want := int64(-1)
	if h := r.Header.Get("If-Match"); h != "" {
		v, err := strconv.ParseInt(h, 10, 64)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "If-Match must be a version number")
			return
		}
		want = v
	}
	key := r.PathValue("key")
	s.mu.Lock()
	cur, exists := s.data[key]
	if want >= 0 {
		have := int64(0)
		if exists {
			have = cur.Version
		}
		if have != want {
			s.mu.Unlock()
			writeErr(w, http.StatusPreconditionFailed, "version mismatch")
			return
		}
	}
	it := Item{Key: key, Value: body.Value, Version: cur.Version + 1}
	s.data[key] = it
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, it)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	it, ok := s.data[r.PathValue("key")]
	s.mu.Unlock()
	if !ok {
		writeErr(w, http.StatusNotFound, "key not found")
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func (s *server) del(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	s.mu.Lock()
	_, ok := s.data[key]
	delete(s.data, key)
	s.mu.Unlock()
	if !ok {
		writeErr(w, http.StatusNotFound, "key not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	prefix := r.URL.Query().Get("prefix")
	items := []Item{}
	s.mu.Lock()
	for k, it := range s.data {
		if strings.HasPrefix(k, prefix) {
			items = append(items, it)
		}
	}
	s.mu.Unlock()
	slices.SortFunc(items, func(a, b Item) int { return strings.Compare(a.Key, b.Key) })
	writeJSON(w, http.StatusOK, map[string][]Item{"items": items})
}
¦package api

// Read README.md, then build the HTTP API here.
»
