package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type resp struct {
	code int
	ct   string
	body map[string]any
	raw  string
}

func call(t *testing.T, h http.Handler, method, path, body string, hdr ...string) resp {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	r := resp{code: rec.Code, ct: rec.Header().Get("Content-Type"), raw: rec.Body.String()}
	json.Unmarshal(rec.Body.Bytes(), &r.body)
	return r
}

func TestAPI(t *testing.T) {
	t.Run("put then get", func(t *testing.T) {
		h := NewServer()
		r := call(t, h, "PUT", "/v1/keys/a", `{"value":"1"}`)
		if r.code != 200 || r.body["version"] != 1.0 || r.body["key"] != "a" || r.body["value"] != "1" {
			t.Fatalf("PUT: %d %s", r.code, r.raw)
		}
		r = call(t, h, "GET", "/v1/keys/a", "")
		if r.code != 200 || r.body["value"] != "1" || !strings.HasPrefix(r.ct, "application/json") {
			t.Fatalf("GET: %d %q %s", r.code, r.ct, r.raw)
		}
	})
	t.Run("versions increase", func(t *testing.T) {
		h := NewServer()
		call(t, h, "PUT", "/v1/keys/a", `{"value":"1"}`)
		r := call(t, h, "PUT", "/v1/keys/a", `{"value":"2"}`)
		if r.body["version"] != 2.0 {
			t.Fatalf("second PUT version = %v, want 2", r.body["version"])
		}
	})
	t.Run("missing key is a JSON 404", func(t *testing.T) {
		r := call(t, NewServer(), "GET", "/v1/keys/nope", "")
		if r.code != 404 || r.body["error"] == nil || !strings.HasPrefix(r.ct, "application/json") {
			t.Fatalf("got %d %q %s", r.code, r.ct, r.raw)
		}
	})
	t.Run("delete", func(t *testing.T) {
		h := NewServer()
		call(t, h, "PUT", "/v1/keys/a", `{"value":"1"}`)
		if r := call(t, h, "DELETE", "/v1/keys/a", ""); r.code != 204 || r.raw != "" {
			t.Fatalf("DELETE: %d %q", r.code, r.raw)
		}
		if r := call(t, h, "DELETE", "/v1/keys/a", ""); r.code != 404 {
			t.Fatalf("second DELETE: %d", r.code)
		}
		if r := call(t, h, "PUT", "/v1/keys/a", `{"value":"x"}`); r.body["version"] != 1.0 {
			t.Fatal("re-created key should start at version 1")
		}
	})
	t.Run("if-match", func(t *testing.T) {
		h := NewServer()
		call(t, h, "PUT", "/v1/keys/a", `{"value":"1"}`)
		if r := call(t, h, "PUT", "/v1/keys/a", `{"value":"2"}`, "If-Match", "5"); r.code != 412 {
			t.Fatalf("stale If-Match: %d, want 412", r.code)
		}
		if r := call(t, h, "PUT", "/v1/keys/a", `{"value":"2"}`, "If-Match", "1"); r.code != 200 || r.body["version"] != 2.0 {
			t.Fatalf("correct If-Match: %d %s", r.code, r.raw)
		}
		if r := call(t, h, "PUT", "/v1/keys/a", `{"value":"3"}`, "If-Match", "0"); r.code != 412 {
			t.Fatalf("If-Match 0 on existing key: %d, want 412", r.code)
		}
		if r := call(t, h, "PUT", "/v1/keys/new", `{"value":"3"}`, "If-Match", "0"); r.code != 200 {
			t.Fatalf("If-Match 0 on new key: %d, want 200", r.code)
		}
		if r := call(t, h, "PUT", "/v1/keys/a", `{"value":"3"}`, "If-Match", "abc"); r.code != 400 {
			t.Fatalf("bad If-Match: %d, want 400", r.code)
		}
	})
	t.Run("bad bodies", func(t *testing.T) {
		h := NewServer()
		if r := call(t, h, "PUT", "/v1/keys/a", `{"value":`); r.code != 400 || r.body["error"] == nil {
			t.Fatalf("broken JSON: %d %s", r.code, r.raw)
		}
		if r := call(t, h, "PUT", "/v1/keys/a", `{"valu":"x"}`); r.code != 400 {
			t.Fatalf("unknown field: %d, want 400", r.code)
		}
		big := `{"value":"` + strings.Repeat("x", 70<<10) + `"}`
		if r := call(t, h, "PUT", "/v1/keys/a", big); r.code != 413 {
			t.Fatalf("huge body: %d, want 413", r.code)
		}
	})
	t.Run("list with prefix", func(t *testing.T) {
		h := NewServer()
		for _, k := range []string{"app.b", "db.x", "app.a"} {
			call(t, h, "PUT", "/v1/keys/"+k, `{"value":"v"}`)
		}
		r := call(t, h, "GET", "/v1/keys?prefix=app.", "")
		items, _ := r.body["items"].([]any)
		if r.code != 200 || len(items) != 2 || items[0].(map[string]any)["key"] != "app.a" {
			t.Fatalf("list: %d %s", r.code, r.raw)
		}
		r = call(t, NewServer(), "GET", "/v1/keys?prefix=zzz", "")
		if !strings.Contains(r.raw, `"items":[]`) {
			t.Fatalf("empty list should be [] not null: %s", r.raw)
		}
	})
	t.Run("method not allowed", func(t *testing.T) {
		if r := call(t, NewServer(), "POST", "/v1/keys/a", "{}"); r.code != 405 {
			t.Fatalf("POST: %d, want 405", r.code)
		}
	})
	t.Run("concurrent if-match has one winner", func(t *testing.T) {
		h := NewServer()
		call(t, h, "PUT", "/v1/keys/c", `{"value":"0"}`)
		var wg sync.WaitGroup
		var mu sync.Mutex
		wins := 0
		for i := range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r := call(t, h, "PUT", "/v1/keys/c", fmt.Sprintf(`{"value":"%d"}`, i), "If-Match", "1")
				if r.code == 200 {
					mu.Lock()
					wins++
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		if wins != 1 {
			t.Fatalf("%d writers won the same If-Match, want exactly 1", wins)
		}
	})
}
