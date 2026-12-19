«# syntax=docker/dockerfile:1

# ---- build stage ----
FROM golang:1.24-alpine AS build
WORKDIR /src
# Dependencies first, so this layer is cached until go.mod changes.
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" \
    -o /out/chocod ./exercises/149_build_dockerfile

# ---- runtime stage ----
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/chocod /chocod
USER nonroot:nonroot
EXPOSE 2379 2380
ENTRYPOINT ["/chocod"]
¦# Read README.md, then write the Dockerfile here.
»
