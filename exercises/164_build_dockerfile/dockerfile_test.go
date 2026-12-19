package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

type instr struct {
	cmd  string
	args string
}

func parse(t *testing.T) (all []instr, stages [][]instr) {
	t.Helper()
	b, err := os.ReadFile("Dockerfile")
	if err != nil {
		t.Fatalf("read Dockerfile: %v", err)
	}
	text := strings.ReplaceAll(string(b), "\\\n", " ")
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cmd, args, _ := strings.Cut(line, " ")
		in := instr{strings.ToUpper(cmd), strings.TrimSpace(args)}
		all = append(all, in)
		if in.cmd == "FROM" {
			stages = append(stages, nil)
		}
		if len(stages) > 0 {
			stages[len(stages)-1] = append(stages[len(stages)-1], in)
		}
	}
	return all, stages
}

func find(ins []instr, cmd string) []instr {
	var out []instr
	for _, in := range ins {
		if in.cmd == cmd {
			out = append(out, in)
		}
	}
	return out
}

func TestDockerfile(t *testing.T) {
	all, stages := parse(t)
	t.Run("multi-stage with named golang build stage", func(t *testing.T) {
		if len(stages) < 2 || len(stages[0]) == 0 {
			t.Fatalf("found %d FROM lines, want at least 2", len(stages))
		}
		first := stages[0][0].args
		if !regexp.MustCompile(`(?i)^golang:1\.\d+\S*\s+AS\s+\w+`).MatchString(first) {
			t.Fatalf("first stage %q should be FROM golang:<pinned version> AS <name>", first)
		}
	})
	t.Run("static stripped build", func(t *testing.T) {
		if len(stages) == 0 {
			t.Fatal("no FROM yet")
		}
		build := ""
		for _, r := range find(stages[0], "RUN") {
			if strings.Contains(r.args, "go build") {
				build = r.args
			}
		}
		if build == "" {
			t.Fatal("no RUN ... go build in the first stage")
		}
		for _, want := range []string{"CGO_ENABLED=0", "-trimpath", "-s -w", "-o "} {
			if !strings.Contains(build, want) {
				t.Errorf("go build line is missing %q", want)
			}
		}
	})
	t.Run("minimal final image", func(t *testing.T) {
		if len(stages) == 0 {
			t.Fatal("no stages")
		}
		last := stages[len(stages)-1][0].args
		if !(strings.HasPrefix(last, "scratch") || strings.HasPrefix(last, "gcr.io/distroless/static")) {
			t.Fatalf("final stage is %q, want scratch or gcr.io/distroless/static", last)
		}
	})
	t.Run("copies the binary from the build stage", func(t *testing.T) {
		if len(stages) < 2 {
			t.Fatal("need two stages")
		}
		ok := false
		for _, c := range find(stages[len(stages)-1], "COPY") {
			ok = ok || strings.HasPrefix(c.args, "--from=")
		}
		if !ok {
			t.Fatal("final stage needs COPY --from=<build stage>")
		}
	})
	t.Run("non-root user", func(t *testing.T) {
		if len(stages) == 0 {
			t.Fatal("no stages")
		}
		users := find(stages[len(stages)-1], "USER")
		if len(users) == 0 {
			t.Fatal("no USER in the final stage, so it runs as root")
		}
		u := strings.Split(users[len(users)-1].args, ":")[0]
		if u == "root" || u == "0" {
			t.Fatalf("USER %s is root", u)
		}
		if !regexp.MustCompile(`^[1-9][0-9]*$`).MatchString(u) {
			t.Fatalf("USER %s is not numeric; Kubernetes runAsNonRoot cannot verify a user name", u)
		}
	})
	t.Run("exposes client and peer ports", func(t *testing.T) {
		ports := ""
		for _, e := range find(all, "EXPOSE") {
			ports += " " + e.args
		}
		for _, p := range []string{"2379", "2380"} {
			if !strings.Contains(ports, p) {
				t.Errorf("EXPOSE %s missing", p)
			}
		}
	})
	t.Run("exec form entrypoint", func(t *testing.T) {
		eps := find(all, "ENTRYPOINT")
		if len(eps) == 0 {
			t.Fatal("no ENTRYPOINT")
		}
		if ep := eps[len(eps)-1].args; !strings.HasPrefix(ep, "[") {
			t.Fatalf("ENTRYPOINT %s is shell form; use JSON form so SIGTERM reaches the process", ep)
		}
	})
	t.Run("dependency layer cached before source copy", func(t *testing.T) {
		if len(stages) == 0 {
			t.Fatal("no FROM yet")
		}
		modCopy, download, srcCopy := -1, -1, -1
		for i, in := range stages[0] {
			switch {
			case in.cmd == "COPY" && strings.Contains(in.args, "go.mod") && modCopy < 0:
				modCopy = i
			case in.cmd == "RUN" && strings.Contains(in.args, "go mod download") && download < 0:
				download = i
			case in.cmd == "COPY" && regexp.MustCompile(`^\.\s+\.`).MatchString(in.args) && srcCopy < 0:
				srcCopy = i
			}
		}
		if modCopy < 0 || download < 0 || srcCopy < 0 || !(modCopy < download && download < srcCopy) {
			t.Fatalf("want COPY go.mod, then RUN go mod download, then COPY . . (got positions %d %d %d)", modCopy, download, srcCopy)
		}
	})
	t.Run("pinned and no remote ADD", func(t *testing.T) {
		for _, in := range all {
			if in.cmd == "FROM" && (strings.Contains(in.args, ":latest") || !strings.ContainsAny(strings.Fields(in.args)[0], ":@") && !strings.HasPrefix(in.args, "scratch")) {
				t.Errorf("unpinned base image: FROM %s", in.args)
			}
			if in.cmd == "ADD" && strings.Contains(in.args, "http") {
				t.Errorf("remote ADD: %s", in.args)
			}
		}
	})
}
