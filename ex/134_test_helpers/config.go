// The testing package has helpers that make tests clean and leak-free:
//
//	t.Helper()          marks a helper, so failures point at the CALLER's line
//	t.TempDir()         a fresh directory, deleted automatically after the test
//	t.Setenv(k, v)      sets an env var and restores it after the test
//	t.Cleanup(func())   runs when the test ends (LIFO, like defer, but for helpers)
//
// Without them, tests leave files in /tmp, leak env vars into other tests,
// and report failures on a line inside the helper instead of where you
// called it. Fill the blanks in config_test.go.
package config

import (
	"os"
	"strings"
)

// Load reads key=value lines from the file named by $CHOCO_CONFIG.
func Load() (map[string]string, error) {
	b, err := os.ReadFile(os.Getenv("CHOCO_CONFIG"))
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			out[k] = v
		}
	}
	return out, nil
}
