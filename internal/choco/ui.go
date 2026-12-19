package choco

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
)

var useColor = os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"

func paint(code, s string) string {
	if !useColor {
		return s
	}
	return "\033[" + code + "m" + s + "\033[0m"
}

func bold(s string) string   { return paint("1", s) }
func dim(s string) string    { return paint("2", s) }
func red(s string) string    { return paint("31", s) }
func green(s string) string  { return paint("32", s) }
func yellow(s string) string { return paint("33", s) }
func cyan(s string) string   { return paint("36", s) }
func brown(s string) string  { return paint("38;5;130", s) }

func bar(done, total, width int) string {
	if total == 0 {
		return ""
	}
	filled := done * width / total
	return brown(strings.Repeat("█", filled)) + dim(strings.Repeat("░", width-filled))
}

func grade(score float64) string {
	switch {
	case score >= 97:
		return "A+"
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	}
	return "keep going"
}

func pick(xs []string) string { return xs[rand.IntN(len(xs))] }

var cheers = []string{
	"Nice! One more chip in the jar.",
	"Clean. The gophers approve.",
	"That compiled AND it was right. Rare combo.",
	"Solid work. Onward!",
	"Crunchy. Next one.",
}

var nudgesCompile = []string{
	"Not yet, and that is completely fine. The compiler message names the file and line: start there.",
	"Every Go programmer has stared at this exact kind of error. You've got this.",
	"Take a breath, re-read the comments in the file. The story there is the hint.",
}

var nudgesOutput = []string{
	"It compiles! Now compare the expected and actual output line by line; the arrow marks the first difference.",
	"Close enough to taste it. Which line is the first one that differs, and why?",
	"Re-read the comments at the top of the file. They describe exactly the behaviour being checked.",
}

var nudgesTests = []string{
	"Every passing test is progress, and your score already counts it. Pick the first failing test and read its message.",
	"Run just one test while you work: go test ./<dir> -run TestName -v",
	"Re-read the step in the README that the failing test is about. The tests follow the README in order.",
}

func banner() string {
	return brown(`
   ___  ___   ___ _  _  ___   ___ ___   ___ _  _ ___ ___  ___
  / __|/ _ \ / __| || |/ _ \ / __/ _ \ / __| || |_ _| _ \/ __|
 | (_ | (_) | (__| __ | (_) | (_| (_) | (__| __ || ||  _/\__ \
  \___|\___/ \___|_||_|\___/ \___\___/ \___|_||_|___|_|  |___/`) + "\n" +
		dim("   learn Go one chip at a time, and build Raft along the way") + "\n"
}

func indent(s, pad string) string {
	if s == "" {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = pad + l
	}
	return strings.Join(lines, "\n")
}

func clip(s string, maxLines int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= maxLines {
		return s
	}
	return strings.Join(lines[:maxLines], "\n") + "\n" + dim(fmt.Sprintf("... (%d more lines)", len(lines)-maxLines))
}

// sideBySide prints expected vs actual and marks the first differing line.
func diffView(want, got string) string {
	w := strings.Split(want, "\n")
	g := strings.Split(got, "\n")
	if got == "" {
		g = nil
	}
	var b strings.Builder
	n := max(len(w), len(g))
	firstBad := -1
	for i := 0; i < n; i++ {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl != gl && firstBad < 0 {
			firstBad = i
		}
	}
	b.WriteString(bold("  expected output:") + "\n")
	for i, l := range w {
		mark := "   "
		if i == firstBad {
			mark = yellow(" > ")
		}
		b.WriteString(mark + green(l) + "\n")
	}
	b.WriteString(bold("  your output:") + "\n")
	if len(g) == 0 {
		b.WriteString(dim("   (nothing printed)") + "\n")
	}
	for i, l := range g {
		mark := "   "
		if i == firstBad {
			mark = yellow(" > ")
		}
		col := green
		if i >= len(w) || w[i] != l {
			col = red
		}
		b.WriteString(mark + col(l) + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}
