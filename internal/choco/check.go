package choco

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Result is the outcome of checking one exercise.
type Result struct {
	Passed    bool
	Score     int    // 0..100 partial credit
	Compiled  bool   // false when the code does not build
	Output    string // what the learner should look at (compiler errors, test output, ...)
	Got       string // stdout, mode "run"
	Want      string // expected stdout, mode "run"
	TimedOut  bool
	Skipped   string // non-empty when a required service is missing
	TestsPass int
	TestsAll  int
}

var (
	raceOnce  sync.Once
	raceAvail bool
)

// raceSupported reports whether `go run -race` can work here (needs cgo and a C compiler).
func raceSupported() bool {
	raceOnce.Do(func() {
		out, err := exec.Command("go", "env", "CGO_ENABLED").Output()
		if err != nil || strings.TrimSpace(string(out)) != "1" {
			return
		}
		cc, _ := exec.Command("go", "env", "CC").Output()
		_, err = exec.LookPath(strings.Fields(string(cc) + " gcc")[0])
		raceAvail = err == nil
	})
	return raceAvail
}

// services maps a requirement name to a probe and a friendly fix.
var services = map[string]struct {
	addr func() string
	fix  string
}{
	"postgres": {
		addr: func() string { return envOr("CHOCO_PG_ADDR", "localhost:5432") },
		fix:  "start it with:  docker compose up -d postgres   (see exercises/eco/README.md)",
	},
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func goEnv(root string, e Exercise) []string {
	env := os.Environ()
	if e.Module == "eco" {
		// Maintainers can point the eco module at an alternate go.mod.
		if extra := os.Getenv("CHOCO_ECO_GOFLAGS"); extra != "" {
			env = append(env, "GOFLAGS="+extra)
		}
	}
	return env
}

// ensureEcoDeps downloads third-party modules the first time an eco exercise runs.
func ensureEcoDeps(root string, e Exercise, say func(string)) error {
	if e.Module != "eco" || os.Getenv("CHOCO_ECO_GOFLAGS") != "" {
		return nil
	}
	dir := filepath.Join(root, "exercises", "eco")
	if _, err := os.Stat(filepath.Join(dir, "go.sum")); err == nil {
		return nil
	}
	say("First ecosystem exercise! Downloading gRPC, Redis, Postgres and friends (one time only)...")
	cmd := exec.Command("go", "mod", "tidy", "-e")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("go mod tidy failed: %v\n%s", err, out)
	}
	return nil
}

func check(root string, e Exercise, dirOverride string) Result {
	dir := filepath.Join(root, e.Dir)
	if dirOverride != "" {
		dir = dirOverride
	}
	for _, req := range e.Requires {
		s, ok := services[req]
		if !ok {
			continue
		}
		c, err := net.DialTimeout("tcp", s.addr(), 700*time.Millisecond)
		if err != nil {
			return Result{Skipped: fmt.Sprintf("this exercise needs %s at %s, which is not reachable.\n  %s", req, s.addr(), s.fix)}
		}
		c.Close()
	}

	timeout := time.Duration(e.Timeout) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	race := e.Race && raceSupported()
	if e.Mode == "test" {
		return runTest(ctx, root, e, dir, race)
	}
	return runMain(ctx, root, e, dir, race)
}

func runMain(ctx context.Context, root string, e Exercise, dir string, race bool) Result {
	// Build first so compile errors and runtime output are clearly separated.
	bin := filepath.Join(os.TempDir(), "choco-"+e.ID+"-"+fmt.Sprint(os.Getpid()))
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	defer os.Remove(bin)
	args := []string{"build", "-o", bin}
	if race {
		args = append(args, "-race")
	}
	args = append(args, ".")
	build := exec.CommandContext(ctx, "go", args...)
	build.Dir = dir
	build.Env = goEnv(root, e)
	if out, err := build.CombinedOutput(); err != nil {
		return Result{Output: tidyCompilerOutput(string(out), dir, root)}
	}

	run := exec.CommandContext(ctx, bin)
	run.Dir = dir
	var stdout, stderr bytes.Buffer
	run.Stdout, run.Stderr = &stdout, &stderr
	err := run.Run()
	r := Result{Compiled: true, Got: normalize(stdout.String()), Want: normalize(e.Expected)}
	if ctx.Err() == context.DeadlineExceeded {
		r.TimedOut = true
	}
	r.Output = strings.TrimRight(stderr.String(), "\n")
	r.Score = lineScore(r.Got, r.Want)
	exitOK := err == nil
	r.Passed = exitOK && !r.TimedOut && r.Got == r.Want
	if r.Passed {
		r.Score = 100
	} else if r.Score == 100 {
		r.Score = 95 // right output but crashed, raced or timed out
	}
	return r
}

type testEvent struct {
	Action  string
	Test    string
	Output  string
	Package string
}

func runTest(ctx context.Context, root string, e Exercise, dir string, race bool) Result {
	args := []string{"test", "-json", "-count=1"}
	if race {
		args = append(args, "-race")
	}
	args = append(args, ".")
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	cmd.Env = goEnv(root, e)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()

	results := map[string]string{} // test name -> pass/fail
	order := []string{}
	var outLines []string
	buildFailed := false
	sc := bufio.NewScanner(&stdout)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		var ev testEvent
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			outLines = append(outLines, sc.Text())
			continue
		}
		switch ev.Action {
		case "output":
			outLines = append(outLines, strings.TrimRight(ev.Output, "\n"))
		case "build-output":
			outLines = append(outLines, strings.TrimRight(ev.Output, "\n"))
		case "build-fail":
			buildFailed = true
		case "pass", "fail", "skip":
			if ev.Test != "" {
				if _, seen := results[ev.Test]; !seen {
					order = append(order, ev.Test)
				}
				results[ev.Test] = ev.Action
			}
		}
	}
	// Only leaf tests count, so a parent with 4 subtests is worth 4 points, not 5.
	pass, all := 0, 0
	for _, name := range order {
		leaf := true
		for _, other := range order {
			if strings.HasPrefix(other, name+"/") {
				leaf = false
				break
			}
		}
		if !leaf || results[name] == "skip" {
			continue
		}
		all++
		if results[name] == "pass" {
			pass++
		}
	}
	text := strings.Join(filterTestNoise(outLines), "\n")
	if s := strings.TrimSpace(stderr.String()); s != "" {
		text = strings.TrimSpace(text + "\n" + s)
	}
	r := Result{Output: tidyCompilerOutput(text, dir, root), TestsPass: pass, TestsAll: all}
	r.Compiled = !buildFailed && all > 0
	if ctx.Err() == context.DeadlineExceeded {
		r.TimedOut = true
	}
	if all > 0 {
		r.Score = pass * 100 / all
	}
	r.Passed = runErr == nil && all > 0 && pass == all && !r.TimedOut
	if !r.Passed && r.Score == 100 {
		r.Score = 95
	}
	var exitErr *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exitErr) && !r.TimedOut {
		r.Output = runErr.Error()
	}
	return r
}

func filterTestNoise(lines []string) []string {
	var out []string
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" || t == "PASS" || t == "FAIL" || strings.HasPrefix(t, "=== RUN") ||
			strings.HasPrefix(t, "=== PAUSE") || strings.HasPrefix(t, "=== CONT") ||
			strings.HasPrefix(t, "ok  ") || strings.HasPrefix(t, "FAIL\t") || strings.HasPrefix(t, "coverage:") {
			continue
		}
		out = append(out, l)
	}
	return out
}

// tidyCompilerOutput makes paths in compiler errors relative to the repo root.
func tidyCompilerOutput(s, dir, root string) string {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return s
	}
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "# ") {
			continue
		}
		if strings.HasPrefix(line, "./") {
			line = filepath.ToSlash(filepath.Join(rel, line[2:]))
		} else if goFileLine.MatchString(line) {
			line = filepath.ToSlash(filepath.Join(rel, line))
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

var goFileLine = regexp.MustCompile(`^[A-Za-z0-9_.-]+\.go:\d+`)

func normalize(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// lineScore is the share of expected lines you got right, via longest common subsequence.
func lineScore(got, want string) int {
	w := strings.Split(want, "\n")
	g := strings.Split(got, "\n")
	if got == "" {
		g = nil
	}
	if len(w) == 0 {
		return 0
	}
	dp := make([][]int, len(g)+1)
	for i := range dp {
		dp[i] = make([]int, len(w)+1)
	}
	for i := 1; i <= len(g); i++ {
		for j := 1; j <= len(w); j++ {
			if g[i-1] == w[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else {
				dp[i][j] = max(dp[i-1][j], dp[i][j-1])
			}
		}
	}
	matched := dp[len(g)][len(w)]
	// Lines beyond the expected count cost a little too (a wrong line
	// already costs its missing match, so it is not punished twice).
	extra := max(0, len(g)-len(w))
	s := (matched*100 - extra*25) / len(w)
	return max(0, min(100, s))
}
