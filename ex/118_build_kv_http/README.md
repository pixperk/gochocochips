# 118 · Build: chocodb's HTTP API  `[build]`

chocodb needs a front door. Build an HTTP API for a versioned key-value
store with **optimistic concurrency**, the same idea as etcd's
`mod_revision` compares and Kubernetes' `resourceVersion`: a client says
"update this key, but only if it is still at version 7". If someone else
changed it first, the write is rejected instead of silently overwriting.

## What to build (in `api.go`, package `api`)

`func NewServer() http.Handler` returning a handler with an in-memory,
concurrency-safe store. Use the Go 1.22 `ServeMux` patterns.

### Data

```json
{"key": "a", "value": "1", "version": 3}
```

Each key's `version` starts at 1 on creation and increases by 1 on every
successful PUT. Deleting a key forgets it entirely (re-creating starts at 1).

### Endpoints

| Request | Success | Errors |
|---|---|---|
| `PUT /v1/keys/{key}` body `{"value":"..."}` | `200` with the item | `400` bad JSON or unknown fields, `413` body over 64 KiB, `412` If-Match mismatch |
| `GET /v1/keys/{key}` | `200` with the item | `404` |
| `DELETE /v1/keys/{key}` | `204`, empty body | `404` |
| `GET /v1/keys?prefix=p` | `200` `{"items":[...]}` sorted by key | |

Details:

1. **If-Match.** If a PUT has the header `If-Match: 3`, only apply it when
   the key currently exists with version 3. Otherwise reply `412
   Precondition Failed`. `If-Match: 0` means "only if the key does not
   exist yet" (create-only). A non-number in If-Match is a `400`.
2. **Errors are JSON**: `{"error": "some message"}` with the right status.
3. **Every JSON response** has `Content-Type: application/json`.
4. `prefix` may be empty (list everything). An empty list is
   `{"items":[]}`, not `{"items":null}`.
5. Body limit: wrap with `http.MaxBytesReader(w, r.Body, 64<<10)`. When
   decoding fails, `errors.As(err, &maxErr)` with `*http.MaxBytesError`
   tells you it was too large (413), otherwise it is a 400.
6. Wrong methods are answered 405 by the mux automatically. Nice.
7. Safe for concurrent use: one `sync.Mutex` around the map is fine.
   The If-Match check and the write must happen under the SAME lock
   acquisition, or two clients can both pass the check.

## Done when

All tests pass under `-race`.
