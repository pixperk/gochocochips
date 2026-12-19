package choco

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ProgressFile lives at the repo root. Commit it if you want your progress
// to follow you between machines.
const ProgressFile = "progress.json"

// ExState is everything we remember about one exercise.
type ExState struct {
	Status           string    `json:"status"`            // "", "working", "done"
	Attempts         int       `json:"attempts"`          // failed checks of distinct code
	LastFailedHash   string    `json:"last_failed_hash"`  // so re-saving the same code is not a new attempt
	DoneHash         string    `json:"done_hash"`         // code that passed; unchanged code is not re-checked
	BestScore        int       `json:"best_score"`        // 0..100 partial credit
	HintsSeen        int       `json:"hints_seen"`        // hints are free, we just count them
	SolutionRevealed bool      `json:"solution_revealed"` // looked before solving
	FirstSeen        time.Time `json:"first_seen,omitzero"`
	CompletedAt      time.Time `json:"completed_at,omitzero"`
}

// Progress is the whole progress.json.
type Progress struct {
	Version   int                 `json:"version"`
	StartedAt time.Time           `json:"started_at"`
	Exercises map[string]*ExState `json:"exercises"`
}

func loadProgress(root string) (*Progress, error) {
	p := &Progress{Version: 1, StartedAt: time.Now(), Exercises: map[string]*ExState{}}
	b, err := os.ReadFile(filepath.Join(root, ProgressFile))
	if os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, p); err != nil {
		return nil, err
	}
	if p.Exercises == nil {
		p.Exercises = map[string]*ExState{}
	}
	return p, nil
}

func (p *Progress) save(root string) error {
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(root, ProgressFile+".tmp")
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(root, ProgressFile)) // atomic on POSIX
}

func (p *Progress) get(id string) *ExState {
	s, ok := p.Exercises[id]
	if !ok {
		s = &ExState{}
		p.Exercises[id] = s
	}
	return s
}

// score is the grade for one exercise, 0..100.
// Solved on your own: 100. Solved after peeking at the solution: 60.
// Not solved yet: your best partial score, capped at 90 (60 after peeking).
func (s *ExState) score() int {
	switch {
	case s == nil:
		return 0
	case s.Status == "done" && s.SolutionRevealed:
		return 60
	case s.Status == "done":
		return 100
	case s.SolutionRevealed:
		return min(s.BestScore, 60)
	default:
		return min(s.BestScore, 90)
	}
}

// hashDir fingerprints every regular file in an exercise directory.
func hashDir(dir string) (string, error) {
	var files []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() && path != dir && strings.HasPrefix(name, ".") {
			return filepath.SkipDir
		}
		// Ignore editor droppings (vim swap files, backups, macOS metadata),
		// so opening a file is never counted as an attempt.
		if d.Type().IsRegular() && !strings.HasPrefix(name, ".") && !strings.HasSuffix(name, "~") &&
			!strings.HasSuffix(name, ".swp") && !strings.HasPrefix(name, "#") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	sort.Strings(files)
	h := sha256.New()
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		rel, _ := filepath.Rel(dir, f)
		h.Write([]byte(rel))
		h.Write([]byte{0})
		h.Write(b)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}
