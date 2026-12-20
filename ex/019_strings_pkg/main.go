// The strings package is a toolbox: Split, Cut, Fields, HasPrefix,
// TrimSuffix, Contains, Join, ToLower, Repeat ...
// strings.Builder builds big strings without copying over and over.
//
// Let's parse Docker image references, simplified from the
// distribution/reference package Docker uses:
//
//	nginx                         -> docker.io / library/nginx : latest
//	redis:7                       -> docker.io / library/redis : 7
//	ghcr.io/pixperk/chocodb:v1    -> ghcr.io   / pixperk/chocodb : v1
//
// Rule: the first path component is a registry only if it contains
// a dot or a colon (or is "localhost").
package main

import (
	"fmt"
	"strings"
)

type ref struct{ registry, repo, tag string }

func parse(s string) ref {
	r := ref{registry: "docker.io", tag: "latest"}
	// strings.Cut splits around the first separator: before, after, found.
	if first, rest, ok := strings.Cut(s, "/"); ok && (strings.ContainsAny(first, ".:") || first == "localhost") {
		r.registry, s = first, rest
	}
	// The tag is after the LAST colon (registries can have ports).
	if i := strings.«LastIndex¦???»(s, ":"); i >= 0 {
		s, r.tag = s[:i], s[i+1:]
	}
	if r.registry == "docker.io" && !strings.Contains(s, "/") {
		s = "library/" + s
	}
	r.repo = s
	return r
}

func main() {
	for _, in := range []string{"nginx", "redis:7", "ghcr.io/pixperk/chocodb:v1", "localhost:5000/app:dev"} {
		r := parse(in)
		fmt.Printf("%-28s %s/%s:%s\n", in, r.registry, r.repo, r.tag)
	}

	// Builder: write pieces, then String() once.
	var b strings.Builder
	for i, layer := range []string{"base", "deps", "app"} {
		if i > 0 {
			b.WriteString(" -> ")
		}
		«b.WriteString(layer)¦???»
	}
	fmt.Println(b.String())

	fmt.Println(strings.Fields("  RUN   go build   ./...  "), strings.Join([]string{"a", "b"}, ","))
}
