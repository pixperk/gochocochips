package choco

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Chapter groups exercises under one topic.
type Chapter struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Blurb string `json:"blurb"`
}

// Exercise is one entry of course.json. The file is generated, do not edit by hand.
type Exercise struct {
	ID       string   `json:"id"`       // "042"
	Slug     string   `json:"slug"`     // "042_select"
	Dir      string   `json:"dir"`      // repo-relative directory
	Title    string   `json:"title"`    // short human title
	Chapter  string   `json:"chapter"`  // chapter id
	Kind     string   `json:"kind"`     // "fix" (fill in the blanks) or "build" (instructions only)
	Mode     string   `json:"mode"`     // "run" (compare stdout) or "test" (go test)
	Race     bool     `json:"race"`     // run with the race detector when available
	Timeout  int      `json:"timeout"`  // seconds
	Requires []string `json:"requires"` // external services, e.g. "postgres"
	Module   string   `json:"module"`   // "root" or "eco"
	Raft     bool     `json:"raft"`     // part of the running Raft thread
	Hints    []string `json:"hints"`    // progressively more specific
	Expected string   `json:"expected"` // expected stdout for mode "run"
}

// Course is the parsed course.json.
type Course struct {
	Version   int        `json:"version"`
	Chapters  []Chapter  `json:"chapters"`
	Exercises []Exercise `json:"exercises"`
}

func (c *Course) chapter(id string) Chapter {
	for _, ch := range c.Chapters {
		if ch.ID == id {
			return ch
		}
	}
	return Chapter{ID: id, Title: id}
}

// find accepts "42", "042" or a slug like "042_select".
func (c *Course) find(key string) (int, bool) {
	key = strings.TrimSpace(key)
	for i, e := range c.Exercises {
		if e.ID == key || e.Slug == key || strings.TrimLeft(e.ID, "0") == strings.TrimLeft(key, "0") {
			return i, true
		}
	}
	return -1, false
}

// findRoot walks up from the working directory until it finds course.json.
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "course.json")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not find course.json; run choco from inside the gochocochips repo")
		}
		dir = parent
	}
}

func loadCourse(root string) (*Course, error) {
	b, err := os.ReadFile(filepath.Join(root, "course.json"))
	if err != nil {
		return nil, err
	}
	var c Course
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("course.json: %w", err)
	}
	return &c, nil
}
