package config

import (
	"os"
	"path/filepath"
	"testing"
)

var cleanedUp []string

// writeConfig creates a config file in a temp dir and points CHOCO_CONFIG at it.
func writeConfig(t *testing.T, content string) string {
	t.«Helper()¦???»
	dir := t.«TempDir()¦???»
	path := filepath.Join(dir, "chocodb.conf")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.«Setenv("CHOCO_CONFIG", path)¦???»
	t.«Cleanup(func() { cleanedUp = append(cleanedUp, path) })¦???»
	return path
}

func TestLoad(t *testing.T) {
	t.Run("reads keys", func(t *testing.T) {
		writeConfig(t, "node_id=2\nlisten=:2379\n")
		cfg, err := Load()
		if err != nil || cfg["node_id"] != "2" || cfg["listen"] != ":2379" {
			t.Fatalf("Load() = %v, %v", cfg, err)
		}
	})
	t.Run("env restored and dir removed", func(t *testing.T) {
		var path string
		t.Run("inner", func(t *testing.T) {
			path = writeConfig(t, "a=1")
		})
		if os.Getenv("CHOCO_CONFIG") == path {
			t.Fatal("CHOCO_CONFIG leaked out of the inner test")
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("temp file still exists after the inner test")
		}
		if len(cleanedUp) == 0 || cleanedUp[len(cleanedUp)-1] != path {
			t.Fatal("cleanup did not run")
		}
	})
}
