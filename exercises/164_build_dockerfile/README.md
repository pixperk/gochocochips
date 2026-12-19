# 164 · Build: a production Dockerfile for chocod  `[build]`

Package the small server in `chocod.go` into a container image the way
production Go services are packaged. Write it in `Dockerfile` in this
directory. Tests in `dockerfile_test.go` read your Dockerfile and check
the practices below, one subtest each, so every practice you get right
raises your score.

Build context is the **repository root** (the Go module lives there):

```sh
docker build -f exercises/149_build_dockerfile/Dockerfile -t chocodb:dev .
docker run --rm -p 2379:2379 chocodb:dev
curl localhost:2379/livez
```

## The practices (each one is a test)

1. **Multi-stage build.** At least two `FROM` lines. The first stage is a
   named Go build stage: `FROM golang:<version> AS build` (pin a version
   like `1.24` or `1.24-alpine`; never `latest`).
2. **Static binary.** Build with `CGO_ENABLED=0` so the binary needs no
   libc, and use `-trimpath` plus `-ldflags="-s -w"` for a smaller,
   reproducible binary. (`go build ... -o /out/chocod ./exercises/149_build_dockerfile`)
3. **Tiny final image.** The last stage is `FROM scratch` or
   `FROM gcr.io/distroless/static...` (distroless includes CA certificates
   and a nonroot user, and is what Kubernetes components themselves use).
4. **Copy only the binary** from the build stage: `COPY --from=build ...`.
5. **Do not run as root.** A `USER` line in the final stage that is not
   root: `USER nonroot:nonroot` (distroless) or a numeric id like `65532`.
6. **Document ports.** `EXPOSE 2379` (client) and `EXPOSE 2380` (peers),
   on one line or two.
7. **Exec-form entrypoint.** `ENTRYPOINT ["/chocod"]` in JSON form, not
   shell form. Shell form wraps your process in `/bin/sh -c`, which does
   not forward SIGTERM, so graceful shutdown (exercise 162) never runs and
   Kubernetes SIGKILLs you after 30 seconds.
8. **Cache dependencies.** `COPY go.mod` (and `go.sum` if you have one)
   and run `go mod download` **before** `COPY . .`, so changing your code
   does not re-download every module.
9. **No `latest` tags and no `ADD http...`** anywhere. Pin versions;
   download inside a `RUN` with checksum verification if you must.

Bonus (ungraded): add a `.dockerignore`, and try `docker scout` or `trivy`
on the result. Compare the image size with a single-stage `golang` image.
