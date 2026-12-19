// A JSON endpoint done properly:
//   * cap the body size: http.MaxBytesReader (a 10 GB POST must not OOM you)
//   * decode strictly, validate, reply 400 with a JSON error on bad input
//   * set Content-Type: application/json BEFORE writing the body
//   * WriteHeader before Write; after the first Write the status is locked
//
// The Kubernetes API server answers errors with a structured Status object
// ({"kind":"Status","code":422,"reason":"Invalid","message":...}); we keep
// a small version of that idea.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

type createMember struct {
	ID   string `json:"id"`
	Addr string `json:"addr"`
}

type apiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().«Set("Content-Type", "application/json")¦???»
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func addMember(w http.ResponseWriter, r *http.Request) {
	r.Body = http.«MaxBytesReader(w, r.Body, 1024)¦???» // 1 KiB is plenty for this
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var req createMember
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiError{400, "invalid body: " + err.Error()})
		return
	}
	if req.ID == "" || !strings.Contains(req.Addr, ":") {
		writeJSON(w, «http.StatusUnprocessableEntity¦???», apiError{422, "id is required and addr must be host:port"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"member": req, "learner": true})
}

func main() {
	bodies := []string{
		`{"id":"n4","addr":"10.0.0.4:2380"}`,
		`{"id":"n5","adr":"oops"}`,
		`{"id":"","addr":"nowhere"}`,
		`{"id":"n6","addr":"` + strings.Repeat("x", 2000) + `:1"}`,
	}
	for _, b := range bodies {
		rec := httptest.NewRecorder()
		addMember(rec, httptest.NewRequest("POST", "/v1/members", strings.NewReader(b)))
		out := strings.TrimSpace(rec.Body.String())
		if len(out) > 90 {
			out = out[:90] + "..."
		}
		fmt.Println(rec.Code, rec.Header().Get("Content-Type"), out)
	}
}
