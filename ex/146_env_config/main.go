// Twelve-factor apps (12factor.net) take configuration from the
// ENVIRONMENT, so the same image runs in dev, staging and prod. Kubernetes
// injects env vars from ConfigMaps, Secrets and the downward API.
//
// A tiny, dependency-free loader is often all you need. Rules:
//   * every setting has a sane default, OR is required and fails fast
//   * parse and VALIDATE at startup, not on first use at 3am
//   * report ALL problems at once (errors.Join, exercise 038)
//   * never log secret values (exercise 125)
//
// os.LookupEnv tells "unset" apart from "set to empty", os.Getenv does not.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	NodeID          int
	ListenAddr      string
	DataDir         string
	ElectionTimeout time.Duration
	Peers           int
}

func env(key, def string) string {
	if v, ok := os.«LookupEnv(key)¦???»; ok {
		return v
	}
	return def
}

func Load() (Config, error) {
	var c Config
	var errs []error

	id, err := strconv.Atoi(env("CHOCO_NODE_ID", ""))
	if err != nil {
		errs = append(errs, fmt.Errorf("CHOCO_NODE_ID: required integer"))
	}
	c.NodeID = id
	c.ListenAddr = env("CHOCO_LISTEN", ":2379")
	c.DataDir = env("CHOCO_DATA_DIR", "/var/lib/chocodb")

	c.ElectionTimeout, err = time.«ParseDuration(env("CHOCO_ELECTION_TIMEOUT", "1s"))¦???»
	if err != nil {
		errs = append(errs, fmt.Errorf("CHOCO_ELECTION_TIMEOUT: %w", err))
	}
	c.Peers, err = strconv.Atoi(env("CHOCO_PEERS", "3"))
	if err != nil || c.Peers%2 == 0 {
		errs = append(errs, fmt.Errorf("CHOCO_PEERS: must be an odd number, got %q", env("CHOCO_PEERS", "3")))
	}
	return c, «errors.Join(errs...)¦???»
}

func main() {
	os.Clearenv()
	_, err := Load()
	fmt.Println("empty env:")
	fmt.Println(err)

	os.Setenv("CHOCO_NODE_ID", "2")
	os.Setenv("CHOCO_ELECTION_TIMEOUT", "1500ms")
	os.Setenv("CHOCO_PEERS", "4")
	_, err = Load()
	fmt.Println("even peers:")
	fmt.Println(err)

	os.Setenv("CHOCO_PEERS", "5")
	os.Setenv("CHOCO_DATA_DIR", "") // explicitly empty is still "set"
	c, err := Load()
	fmt.Printf("ok: %+v err=%v\n", c, err)
}
