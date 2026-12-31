// Command bs-review-retro gathers what the reviewers of past sessions found.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gaqzi/bjornstack/bs/internal/clock"
	"github.com/gaqzi/bjornstack/bs/internal/retro"
)

// version is written by the flake's build; a build without it, such as go
// build or go test, has this value.
var version = "unknown"

func main() {
	code, says := retro.Exit(run())
	_, _ = fmt.Fprint(os.Stderr, says)
	os.Exit(code)
}

func run() error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find the current folder: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home folder: %w", err)
	}
	projects := filepath.Join(home, ".claude", "projects")

	return retro.New(version, projects, clock.Clock{}, os.Stdout, os.Stderr).Run(dir, os.Args[1:])
}
