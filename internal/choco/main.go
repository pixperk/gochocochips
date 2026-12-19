// Package choco implements the gochocochips runner.
package choco

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// AttemptsBeforeSolution is how many failed tries unlock `choco solution`.
const AttemptsBeforeSolution = 3

type app struct {
	root     string
	course   *Course
	progress *Progress
}

// Main runs the CLI and returns the process exit code.
func Main(args []string) int {
	root, err := findRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, red("error:"), err)
		return 1
	}
	c, err := loadCourse(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, red("error:"), err)
		return 1
	}
	p, err := loadProgress(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, red("error: reading progress.json:"), err)
		return 1
	}
	a := &app{root: root, course: c, progress: p}

	cmd, rest := "next", []string(nil)
	if len(args) > 0 {
		cmd, rest = args[0], args[1:]
	}
	switch cmd {
	case "next", "start":
		return a.next(true)
	case "watch", "w":
		return a.watch()
	case "run", "check":
		if len(rest) == 0 {
			return a.next(true)
		}
		return a.runOne(rest[0])
	case "hint", "h":
		return a.hint(rest)
	case "solution", "sol":
		return a.solution(rest)
	case "reset":
		return a.reset(rest)
	case "status", "s", "progress":
		return a.status(false)
	case "list", "ls":
		return a.status(true)
	case "verify":
		return a.verify(rest)
	case "materialize": // maintainers and CI: write an exercise with its solution applied
		return a.materialize(rest)
	case "help", "-h", "--help":
		fmt.Print(banner() + helpText)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", cmd, helpText)
		return 2
	}
}

const helpText = `
usage: go run ./cmd/choco [command]

  (nothing)        check exercises in order and stop at the first one that needs you
  watch            the same, and re-check every time you save a file  (recommended)
  run <n>          check exercise n right now, out of order
  hint [n]         show the next hint for the current exercise (or n). Hints are FREE.
  solution [n]     show the reference solution. Unlocks after 3 failed attempts.
  reset <n>        restore exercise n to its original starting state
  status           grades and progress per chapter
  list             every exercise with its state

Tips
  * Your progress is saved in progress.json at the repo root. Commit it to sync machines.
  * An "attempt" is a failed check of code you actually changed. Re-saving does not count.
  * Grading: solved on your own = 100, solved after viewing the solution = 60,
    unsolved = your best partial score. Hints never cost anything, so use them!
  * Exercises marked [raft] build up a Raft implementation piece by piece.
  * Set NO_COLOR=1 to turn colors off.
`

// current returns the index of the first exercise that is not done with unchanged code.
func (a *app) current() int {
	for i, e := range a.course.Exercises {
		s := a.progress.Exercises[e.ID]
		if s == nil || s.Status != "done" {
			return i
		}
		if h, err := hashDir(filepath.Join(a.root, e.Dir)); err != nil || h != s.DoneHash {
			return i
		}
	}
	return len(a.course.Exercises)
}

func (a *app) save() {
	if err := a.progress.save(a.root); err != nil {
		fmt.Fprintln(os.Stderr, red("warning: could not save progress:"), err)
	}
}

func (a *app) say(s string) { fmt.Println(dim("  " + s)) }

// next walks the course in order. It returns 0 when everything passes.
func (a *app) next(showBanner bool) int {
	if showBanner {
		fmt.Print(banner())
	}
	start := a.current()
	if start > 0 {
		fmt.Println(dim(fmt.Sprintf("  skipping %d finished exercises (edit one and it gets re-checked)", start)))
	}
	for i := start; i < len(a.course.Exercises); i++ {
		e := a.course.Exercises[i]
		s := a.progress.get(e.ID)
		dir := filepath.Join(a.root, e.Dir)
		h, err := hashDir(dir)
		if err != nil {
			fmt.Println(red("  cannot read "+e.Dir+": "), err)
			return 1
		}
		if s.Status == "done" && s.DoneHash == h {
			continue
		}
		if s.FirstSeen.IsZero() {
			a.chapterIntro(i)
		}
		if s.FirstSeen.IsZero() {
			s.FirstSeen = time.Now()
			if s.Status == "" {
				s.Status = "working"
			}
		}
		fmt.Printf("  %s %s %s\n", dim("checking"), e.Slug, dim("..."))
		if err := ensureEcoDeps(a.root, e, a.say); err != nil {
			fmt.Println(red("  "), err)
			return 1
		}
		r := check(a.root, e, "")
		if r.Skipped != "" {
			fmt.Println(yellow("\n  paused: ") + r.Skipped)
			a.save()
			return 1
		}
		if r.Passed {
			wasDone := s.Status == "done"
			s.Status, s.DoneHash, s.BestScore = "done", h, 100
			if s.CompletedAt.IsZero() {
				s.CompletedAt = time.Now()
			}
			a.save()
			if wasDone {
				fmt.Printf("  %s %s %s\n", green("✓"), e.Slug, dim("(still passing after your edit)"))
			} else {
				fmt.Printf("  %s %s  %s\n", green("✓"), bold(e.Slug), dim(pick(cheers)))
			}
			continue
		}
		if s.Status == "done" {
			s.Status = "working" // they broke a finished one
		}
		if h != s.LastFailedHash {
			s.Attempts++
			s.LastFailedHash = h
		}
		s.BestScore = max(s.BestScore, r.Score)
		a.save()
		a.showFailure(i, e, s, r)
		return 1
	}
	a.finale()
	return 0
}

func (a *app) chapterIntro(i int) {
	e := a.course.Exercises[i]
	if i > 0 && a.course.Exercises[i-1].Chapter == e.Chapter {
		return
	}
	ch := a.course.chapter(e.Chapter)
	fmt.Println()
	fmt.Println(brown("  ┌─ Chapter "+ch.ID+": ") + bold(ch.Title))
	if ch.Blurb != "" {
		fmt.Println(indent(ch.Blurb, brown("  │ ")))
	}
	fmt.Println(brown("  └─"))
}

func (a *app) showFailure(i int, e Exercise, s *ExState, r Result) {
	line := strings.Repeat("─", 64)
	fmt.Println(dim("  " + line))
	tag := ""
	if e.Raft {
		tag = cyan(" [raft]")
	}
	kind := "fill in the blanks"
	if e.Kind == "build" {
		kind = "build it from the instructions"
	}
	fmt.Printf("  %s %s  %s%s\n", red("✗"), bold(e.Slug), e.Title, tag)
	ch := a.course.chapter(e.Chapter)
	fmt.Printf("    %s  %s\n", dim("chapter "+ch.ID+" · "+ch.Title+" ·"), dim(kind))
	if e.Kind == "build" {
		fmt.Printf("    %s %s\n", dim("instructions:"), cyan(filepath.ToSlash(filepath.Join(e.Dir, "README.md"))))
	} else {
		fmt.Printf("    %s %s\n", dim("edit:"), cyan(filepath.ToSlash(e.Dir)+"/"))
	}
	fmt.Println()

	switch {
	case !r.Compiled && e.Mode == "run":
		fmt.Println(bold("  It does not compile yet:"))
		fmt.Println(indent(clip(r.Output, 25), "    "))
	case e.Mode == "run":
		if r.TimedOut {
			fmt.Println(yellow(fmt.Sprintf("  It ran for more than %ds and was stopped. A deadlock or a goroutine that never finishes?", max(e.Timeout, 30))))
		}
		fmt.Println(diffView(r.Want, r.Got))
		if r.Output != "" {
			fmt.Println(bold("  stderr / panic:"))
			fmt.Println(indent(clip(r.Output, 20), "    "))
		}
	default:
		if r.TimedOut {
			fmt.Println(yellow("  The tests ran out of time. Something is blocking forever?"))
		}
		if !r.Compiled {
			fmt.Println(bold("  The tests cannot build yet (that is normal at the start of a build exercise):"))
		} else {
			fmt.Printf("  %s %d of %d tests pass\n", bold("Tests:"), r.TestsPass, r.TestsAll)
		}
		fmt.Println(indent(clip(r.Output, 30), "    "))
	}

	fmt.Println()
	fmt.Printf("  %s %s   %s %s   %s %d\n",
		dim("score this run:"), scoreColor(r.Score), dim("best:"), scoreColor(s.BestScore), dim("attempts:"), s.Attempts)
	nudge := nudgesOutput
	switch {
	case e.Mode == "test":
		nudge = nudgesTests
	case !r.Compiled:
		nudge = nudgesCompile
	}
	fmt.Println("  " + dim(pick(nudge)))
	left := len(e.Hints) - s.HintsSeen
	if left > 0 {
		fmt.Printf("  %s %s  %s\n", cyan("→"), bold("go run ./cmd/choco hint"), dim(fmt.Sprintf("(%d of %d hints left, free, no penalty)", left, len(e.Hints))))
	} else if len(e.Hints) > 0 {
		fmt.Printf("  %s %s\n", cyan("→"), dim("you have seen every hint; `choco hint` shows them again"))
	}
	if s.Attempts >= AttemptsBeforeSolution {
		fmt.Printf("  %s %s  %s\n", cyan("→"), bold("go run ./cmd/choco solution"), dim("(unlocked; solving after peeking scores 60 instead of 100)"))
	} else {
		fmt.Printf("  %s %s\n", cyan("→"), dim(fmt.Sprintf("the solution unlocks after %d more failed attempt(s)", AttemptsBeforeSolution-s.Attempts)))
	}
	fmt.Println()
	done := i
	fmt.Printf("  %s %d/%d\n", bar(done, len(a.course.Exercises), 40), done, len(a.course.Exercises))
}

func scoreColor(n int) string {
	s := fmt.Sprintf("%d/100", n)
	switch {
	case n >= 100:
		return green(s)
	case n >= 50:
		return yellow(s)
	}
	return red(s)
}

func (a *app) finale() {
	total, sum := len(a.course.Exercises), 0
	for _, e := range a.course.Exercises {
		sum += a.progress.Exercises[e.ID].score()
	}
	avg := float64(sum) / float64(max(total, 1))
	fmt.Println()
	fmt.Println(green(bold("  Every chip eaten. You finished gochocochips!")))
	fmt.Printf("  final grade: %s (%.1f)\n", bold(grade(avg)), avg)
	fmt.Println(dim("  You wrote a Raft implementation, a KV store, gRPC and HTTP services, and a pile of"))
	fmt.Println(dim("  concurrency patterns. Go build something of your own. Seriously."))
}

func (a *app) watch() int {
	fmt.Print(banner())
	fmt.Println(dim("  watch mode: save any exercise file to re-check. Ctrl+C to quit."))
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	for {
		code := a.next(false)
		if code == 0 {
			return 0
		}
		i := a.current()
		if i >= len(a.course.Exercises) {
			return 0
		}
		dir := filepath.Join(a.root, a.course.Exercises[i].Dir)
		before, _ := hashDir(dir)
		fmt.Println(dim("  waiting for you to save..."))
		for {
			select {
			case <-stop:
				fmt.Println(dim("\n  progress saved. See you soon!"))
				return 0
			case <-time.After(400 * time.Millisecond):
			}
			if h, _ := hashDir(dir); h != before {
				// Reload in case `choco hint` ran in another terminal.
				if p, err := loadProgress(a.root); err == nil {
					a.progress = p
				}
				fmt.Print("\033[H\033[2J")
				break
			}
		}
	}
}

func (a *app) target(rest []string) (int, bool) {
	if len(rest) > 0 {
		i, ok := a.course.find(rest[0])
		if !ok {
			fmt.Fprintln(os.Stderr, red("no exercise "), rest[0])
		}
		return i, ok
	}
	i := a.current()
	if i >= len(a.course.Exercises) {
		fmt.Println(green("  You have finished everything! Pass an exercise number, e.g. `choco hint 42`."))
		return 0, false
	}
	return i, true
}

func (a *app) runOne(key string) int {
	i, ok := a.course.find(key)
	if !ok {
		fmt.Fprintln(os.Stderr, red("no exercise"), key)
		return 2
	}
	e := a.course.Exercises[i]
	s := a.progress.get(e.ID)
	if s.FirstSeen.IsZero() {
		s.FirstSeen, s.Status = time.Now(), "working"
	}
	if err := ensureEcoDeps(a.root, e, a.say); err != nil {
		fmt.Println(red("  "), err)
		return 1
	}
	h, _ := hashDir(filepath.Join(a.root, e.Dir))
	r := check(a.root, e, "")
	if r.Skipped != "" {
		fmt.Println(yellow("  paused: ") + r.Skipped)
		return 1
	}
	if r.Passed {
		s.Status, s.DoneHash, s.BestScore = "done", h, 100
		if s.CompletedAt.IsZero() {
			s.CompletedAt = time.Now()
		}
		a.save()
		fmt.Printf("  %s %s  %s\n", green("✓"), bold(e.Slug), dim(pick(cheers)))
		return 0
	}
	if h != s.LastFailedHash {
		s.Attempts++
		s.LastFailedHash = h
	}
	s.BestScore = max(s.BestScore, r.Score)
	a.save()
	a.showFailure(i, e, s, r)
	return 1
}

func (a *app) hint(rest []string) int {
	i, ok := a.target(rest)
	if !ok {
		return 1
	}
	e := a.course.Exercises[i]
	s := a.progress.get(e.ID)
	if len(e.Hints) == 0 {
		fmt.Println("  No hints for this one. Re-read the comments in the file, they are the hint!")
		return 0
	}
	if s.HintsSeen < len(e.Hints) {
		s.HintsSeen++
		a.save()
	}
	fmt.Printf("\n  %s %s\n\n", bold("Hints for"), bold(e.Slug))
	for k := 0; k < s.HintsSeen; k++ {
		label := fmt.Sprintf("  hint %d/%d ", k+1, len(e.Hints))
		if k == s.HintsSeen-1 {
			label = cyan(label)
		} else {
			label = dim(label)
		}
		fmt.Println(label + strings.ReplaceAll(e.Hints[k], "\n", "\n             "))
	}
	switch {
	case s.HintsSeen < len(e.Hints):
		fmt.Println(dim("\n  Run hint again for a more specific one. Hints are always free."))
	case s.Status == "done" || s.Attempts >= AttemptsBeforeSolution:
		fmt.Println(dim("\n  That was the most specific hint. `choco solution` is unlocked if you need it."))
	default:
		fmt.Println(dim(fmt.Sprintf("\n  That was the most specific hint. The solution unlocks after %d more failed attempt(s).", AttemptsBeforeSolution-s.Attempts)))
	}
	return 0
}

func (a *app) solution(rest []string) int {
	i, ok := a.target(rest)
	if !ok {
		return 1
	}
	e := a.course.Exercises[i]
	s := a.progress.get(e.ID)
	if s.Status != "done" && s.Attempts < AttemptsBeforeSolution {
		fmt.Printf("\n  %s The solution for %s is still locked.\n", yellow("🔒"), bold(e.Slug))
		fmt.Printf("  Failed attempts so far: %d of %d needed.\n", s.Attempts, AttemptsBeforeSolution)
		fmt.Println("  Struggling a little is how this sticks. Try `go run ./cmd/choco hint` first,")
		fmt.Println("  it is free and gets more specific every time you ask.")
		return 1
	}
	sealed, err := loadSealed(a.root, e.ID)
	if err != nil {
		fmt.Fprintln(os.Stderr, red("cannot open solution:"), err)
		return 1
	}
	if s.Status != "done" && !s.SolutionRevealed {
		s.SolutionRevealed = true
		a.save()
	}
	names := make([]string, 0, len(sealed.Solution))
	for n := range sealed.Solution {
		names = append(names, n)
	}
	sort.Strings(names)
	fmt.Printf("\n  %s %s\n", bold("Reference solution for"), bold(e.Slug))
	fmt.Println(dim("  Do not paste it. Read it, close it, then write yours from memory. That is where the learning happens."))
	for _, n := range names {
		fmt.Println(cyan("\n  ── " + n + " " + strings.Repeat("─", max(2, 56-len(n)))))
		fmt.Println(sealed.Solution[n])
	}
	return 0
}

func (a *app) reset(rest []string) int {
	if len(rest) == 0 {
		fmt.Fprintln(os.Stderr, "usage: choco reset <n>")
		return 2
	}
	i, ok := a.course.find(rest[0])
	if !ok {
		fmt.Fprintln(os.Stderr, red("no exercise"), rest[0])
		return 2
	}
	e := a.course.Exercises[i]
	sealed, err := loadSealed(a.root, e.ID)
	if err != nil {
		fmt.Fprintln(os.Stderr, red("cannot reset:"), err)
		return 1
	}
	for name, content := range sealed.Starter {
		p := filepath.Join(a.root, e.Dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, red("write failed:"), err)
			return 1
		}
	}
	fmt.Printf("  %s restored to its starting state. Your attempts and score are kept.\n", e.Slug)
	return 0
}

func (a *app) status(all bool) int {
	fmt.Print(banner())
	type agg struct{ done, total, score int }
	per := map[string]*agg{}
	sum := 0
	cur := a.current()
	for i, e := range a.course.Exercises {
		g := per[e.Chapter]
		if g == nil {
			g = &agg{}
			per[e.Chapter] = g
		}
		s := a.progress.Exercises[e.ID]
		g.total++
		sc := s.score()
		g.score += sc
		sum += sc
		if s != nil && s.Status == "done" {
			g.done++
		}
		if all {
			mark := dim("·")
			switch {
			case s != nil && s.Status == "done" && s.SolutionRevealed:
				mark = yellow("✓")
			case s != nil && s.Status == "done":
				mark = green("✓")
			case i == cur:
				mark = cyan("▶")
			case s != nil && s.Attempts > 0:
				mark = red("✗")
			}
			extra := ""
			if e.Raft {
				extra = cyan(" [raft]")
			}
			if e.Kind == "build" {
				extra += dim(" [build]")
			}
			if s != nil && s.Status != "done" && s.Attempts > 0 {
				extra += dim(fmt.Sprintf("  best %d, %d attempts", s.BestScore, s.Attempts))
			}
			fmt.Printf("  %s %-28s %s%s\n", mark, e.Slug, e.Title, extra)
		}
	}
	if all {
		fmt.Println()
	}
	for _, ch := range a.course.Chapters {
		g := per[ch.ID]
		if g == nil {
			continue
		}
		fmt.Printf("  %s  %-34s %s %3d/%-3d %s\n", dim(ch.ID), ch.Title, bar(g.done, g.total, 16), g.done, g.total, dim(fmt.Sprintf("avg %d", g.score/g.total)))
	}
	total := len(a.course.Exercises)
	avg := float64(sum) / float64(max(total, 1))
	fmt.Println()
	fmt.Printf("  overall %s  course grade so far: %s %s\n", bar(cur, total, 30), bold(fmt.Sprintf("%.1f", avg)), dim("("+grade(avg)+")"))
	hints, peeks := 0, 0
	for _, s := range a.progress.Exercises {
		hints += s.HintsSeen
		if s.SolutionRevealed {
			peeks++
		}
	}
	fmt.Println(dim(fmt.Sprintf("  hints used: %d (they are free, keep using them)   solutions viewed: %d", hints, peeks)))
	return 0
}

// verify is for maintainers: every starter must fail and every solution must pass.
func (a *app) verify(rest []string) int {
	want := map[string]bool{}
	for _, k := range rest {
		if i, ok := a.course.find(k); ok {
			want[a.course.Exercises[i].ID] = true
		}
	}
	jobs := make(chan Exercise)
	var mu sync.Mutex
	failures := 0
	var wg sync.WaitGroup
	workers := 2
	if n := os.Getenv("CHOCO_VERIFY_WORKERS"); n != "" {
		fmt.Sscan(n, &workers)
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for e := range jobs {
				msg := a.verifyOne(e)
				mu.Lock()
				if msg != "" {
					failures++
					fmt.Printf("%s %s: %s\n", red("FAIL"), e.Slug, msg)
				} else {
					fmt.Printf("%s %s\n", green("ok  "), e.Slug)
				}
				mu.Unlock()
			}
		}()
	}
	for _, e := range a.course.Exercises {
		if len(want) > 0 && !want[e.ID] {
			continue
		}
		if err := ensureEcoDeps(a.root, e, a.say); err != nil {
			fmt.Println(red("eco deps:"), err)
			return 1
		}
		if len(e.Requires) > 0 && os.Getenv("CHOCO_VERIFY_SERVICES") == "" {
			fmt.Printf("%s %s (needs %v; set CHOCO_VERIFY_SERVICES=1)\n", yellow("skip"), e.Slug, e.Requires)
			continue
		}
		jobs <- e
	}
	close(jobs)
	wg.Wait()
	if failures > 0 {
		fmt.Println(red(fmt.Sprintf("%d exercises failed verification", failures)))
		return 1
	}
	fmt.Println(green("all verified"))
	return 0
}

func (a *app) verifyOne(e Exercise) string {
	sealed, err := loadSealed(a.root, e.ID)
	if err != nil {
		return "sealed: " + err.Error()
	}
	base := filepath.Join(a.root, "_choco_verify")
	if e.Module == "eco" {
		base = filepath.Join(a.root, "exercises", "eco", "_choco_verify")
	}
	src := filepath.Join(a.root, e.Dir)
	mk := func(kind string, files map[string]string) (string, error) {
		d := filepath.Join(base, kind+"_"+e.Slug)
		os.RemoveAll(d)
		if err := os.MkdirAll(d, 0o755); err != nil {
			return "", err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return "", err
		}
		for _, en := range entries {
			if en.Type().IsRegular() {
				b, _ := os.ReadFile(filepath.Join(src, en.Name()))
				os.WriteFile(filepath.Join(d, en.Name()), b, 0o644)
			}
		}
		for n, c := range files {
			if err := os.WriteFile(filepath.Join(d, n), []byte(c), 0o644); err != nil {
				return "", err
			}
		}
		return d, nil
	}
	defer os.RemoveAll(filepath.Join(base, "starter_"+e.Slug))
	defer os.RemoveAll(filepath.Join(base, "solution_"+e.Slug))
	sd, err := mk("starter", sealed.Starter)
	if err != nil {
		return err.Error()
	}
	if r := check(a.root, e, sd); r.Passed {
		return "starter already passes"
	}
	sol, err := mk("solution", sealed.Solution)
	if err != nil {
		return err.Error()
	}
	r := check(a.root, e, sol)
	if !r.Passed {
		detail := r.Output
		if e.Mode == "run" && r.Got != r.Want {
			detail += "\n--- want\n" + r.Want + "\n--- got\n" + r.Got
		}
		return "solution does not pass (score " + fmt.Sprint(r.Score) + ")\n" + indent(clip(detail, 40), "    ")
	}
	return ""
}

// materialize copies exercise n into dir with the reference solution applied.
func (a *app) materialize(rest []string) int {
	if len(rest) != 2 {
		fmt.Fprintln(os.Stderr, "usage: choco materialize <n> <dir>")
		return 2
	}
	i, ok := a.course.find(rest[0])
	if !ok {
		fmt.Fprintln(os.Stderr, red("no exercise"), rest[0])
		return 2
	}
	e := a.course.Exercises[i]
	sealed, err := loadSealed(a.root, e.ID)
	if err != nil {
		fmt.Fprintln(os.Stderr, red("sealed:"), err)
		return 1
	}
	if err := os.MkdirAll(rest[1], 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	files := map[string]string{}
	for n, c := range sealed.Starter {
		files[n] = c
	}
	for n, c := range sealed.Solution {
		files[n] = c
	}
	for n, c := range files {
		if err := os.WriteFile(filepath.Join(rest[1], n), []byte(c), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	fmt.Printf("wrote %s with its solution to %s\n", e.Slug, rest[1])
	return 0
}
