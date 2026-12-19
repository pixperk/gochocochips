# The ecosystem module

Chapters 16 to 18 use third-party packages, so their exercises live in this
separate Go module (`exercises/eco/go.mod`). The core course stays on the
standard library only.

| Package | Used for |
|---|---|
| `google.golang.org/grpc`, `google.golang.org/protobuf` | chapter 16, gRPC |
| `github.com/redis/go-redis/v9` | chapter 17, Redis client |
| `github.com/alicebob/miniredis/v2` | chapter 17, an in-process Redis server, so no setup is needed |
| `golang.org/x/sync` | singleflight, errgroup |
| `github.com/jackc/pgx/v5` | chapter 18, Postgres |

The first time you reach an exercise here, `choco` runs `go mod tidy -e`
in this directory to download them and create `go.sum`.

## Postgres (chapter 18)

```sh
docker compose up -d postgres
```

from the repository root. The tests connect to
`postgres://choco:choco@localhost:5432/choco?sslmode=disable`; set
`CHOCO_PG_URL` to use a different database (and `CHOCO_PG_ADDR` so choco's
reachability check looks in the right place). Each test creates its own
uniquely named table and drops it afterwards.

## Generated gRPC code

`proto/kv.proto` defines the KV and Raft services. The generated code is
committed in `gen/kvpb`, so you do not need `protoc` installed. To
regenerate after editing the proto:

```sh
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.1
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
protoc -Iproto --go_out=gen/kvpb --go_opt=paths=source_relative \
  --go-grpc_out=gen/kvpb --go-grpc_opt=paths=source_relative proto/kv.proto
```
