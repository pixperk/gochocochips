package choco

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLineScore(t *testing.T) {
	cases := []struct {
		got, want string
		score     int
	}{
		{"a\nb\nc", "a\nb\nc", 100},
		{"", "a\nb", 0},
		{"a\nx\nc", "a\nb\nc", 66},
		{"a\nb", "a\nb\nc\nd", 50},
		{"a\nb\nc\njunk\njunk", "a\nb\nc", 83},
	}
	for _, c := range cases {
		if got := lineScore(c.got, c.want); got != c.score {
			t.Errorf("lineScore(%q, %q) = %d, want %d", c.got, c.want, got, c.score)
		}
	}
}

func TestNormalize(t *testing.T) {
	if got := normalize("a  \r\nb\t\n\n\n"); got != "a\nb" {
		t.Fatalf("normalize = %q", got)
	}
}

func TestScoreRules(t *testing.T) {
	cases := []struct {
		s    *ExState
		want int
	}{
		{nil, 0},
		{&ExState{Status: "done"}, 100},
		{&ExState{Status: "done", SolutionRevealed: true}, 60},
		{&ExState{Status: "working", BestScore: 95}, 90},
		{&ExState{Status: "working", BestScore: 40}, 40},
		{&ExState{Status: "working", BestScore: 95, SolutionRevealed: true}, 60},
	}
	for _, c := range cases {
		if got := c.s.score(); got != c.want {
			t.Errorf("score(%+v) = %d, want %d", c.s, got, c.want)
		}
	}
}

func TestHashDirIgnoresEditorFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0o644)
	h1, _ := hashDir(dir)
	for _, junk := range []string{".main.go.swp", "main.go~", "#main.go#", ".DS_Store"} {
		os.WriteFile(filepath.Join(dir, junk), []byte("x"), 0o644)
	}
	h2, _ := hashDir(dir)
	if h1 != h2 {
		t.Fatal("editor files changed the hash")
	}
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main // edit"), 0o644)
	if h3, _ := hashDir(dir); h3 == h1 {
		t.Fatal("a real edit did not change the hash")
	}
}

func TestSealRoundTrip(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, ".sealed"), 0o755)
	want := Sealed{Starter: map[string]string{"main.go": "???"}, Solution: map[string]string{"main.go": "fixed"}}
	raw, _ := json.Marshal(want)
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	zw.Write(raw)
	zw.Close()
	b := buf.Bytes()
	xor(b, sealKey("007"))
	os.WriteFile(filepath.Join(root, ".sealed", "007.choco"), b, 0o644)
	got, err := loadSealed(root, "007")
	if err != nil || got.Solution["main.go"] != "fixed" || got.Starter["main.go"] != "???" {
		t.Fatalf("loadSealed = %+v, %v", got, err)
	}
	if _, err := loadSealed(root, "008"); err == nil {
		t.Fatal("missing sealed file should error")
	}
}

func TestFind(t *testing.T) {
	c := &Course{Exercises: []Exercise{{ID: "001", Slug: "001_hello"}, {ID: "042", Slug: "042_select"}}}
	for _, k := range []string{"42", "042", "042_select"} {
		if i, ok := c.find(k); !ok || i != 1 {
			t.Errorf("find(%q) = %d, %v", k, i, ok)
		}
	}
	if _, ok := c.find("999"); ok {
		t.Error("find(999) should fail")
	}
}

func TestProgressSaveLoad(t *testing.T) {
	root := t.TempDir()
	p, _ := loadProgress(root)
	s := p.get("010")
	s.Attempts, s.Status, s.CompletedAt = 3, "done", time.Unix(1, 0)
	if err := p.save(root); err != nil {
		t.Fatal(err)
	}
	q, err := loadProgress(root)
	if err != nil || q.Exercises["010"].Attempts != 3 || q.Exercises["010"].Status != "done" {
		t.Fatalf("reloaded %+v, %v", q.Exercises["010"], err)
	}
	if _, err := os.Stat(filepath.Join(root, ProgressFile+".tmp")); !os.IsNotExist(err) {
		t.Fatal("temp file left behind")
	}
}

// writeModule creates a throwaway module with one exercise directory.
func writeModule(t *testing.T, files map[string]string) (root, dir string) {
	t.Helper()
	root = t.TempDir()
	os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/x\n\ngo 1.23\n"), 0o644)
	dir = filepath.Join(root, "exercises", "001_x")
	os.MkdirAll(dir, 0o755)
	for n, c := range files {
		os.WriteFile(filepath.Join(dir, n), []byte(c), 0o644)
	}
	return root, dir
}

func TestCheckRunMode(t *testing.T) {
	if testing.Short() {
		t.Skip("builds Go code")
	}
	e := Exercise{ID: "001", Dir: "exercises/001_x", Mode: "run", Expected: "a\nb\nc", Timeout: 60}
	root, _ := writeModule(t, map[string]string{"main.go": "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"a\\nX\\nc\") }\n"})
	r := check(root, e, "")
	if r.Passed || !r.Compiled || r.Score != 66 {
		t.Fatalf("partial output: %+v", r)
	}
	root, _ = writeModule(t, map[string]string{"main.go": "package main\nfunc main() { ??? }\n"})
	r = check(root, e, "")
	if r.Compiled || r.Passed || !strings.Contains(r.Output, "exercises/001_x/main.go") {
		t.Fatalf("compile error should mention the repo-relative path: %+v", r)
	}
}

func TestCheckTestModePartialCredit(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go test")
	}
	e := Exercise{ID: "001", Dir: "exercises/001_x", Mode: "test", Timeout: 60}
	root, _ := writeModule(t, map[string]string{
		"x.go": "package x\nfunc Double(n int) int { return n + n }\nfunc Square(n int) int { return n + n }\n",
		"x_test.go": `package x
import "testing"
func TestAll(t *testing.T) {
	t.Run("double", func(t *testing.T) { if Double(3) != 6 { t.Fatal("double") } })
	t.Run("square", func(t *testing.T) { if Square(3) != 9 { t.Fatal("square") } })
	t.Run("zero", func(t *testing.T) { if Square(0) != 0 { t.Fatal("zero") } })
	t.Run("one", func(t *testing.T) { if Square(1) != 1 { t.Fatal("one") } })
}
`,
	})
	r := check(root, e, "")
	if r.Passed || r.TestsAll != 4 || r.TestsPass != 2 || r.Score != 50 {
		t.Fatalf("want 2 of 4 leaf tests and score 50, got %+v", r)
	}
}
