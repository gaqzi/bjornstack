// Command bs-review-retro gathers what the reviewers of past sessions found.
package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gaqzi/bjornstack/bs/internal/clock"
	"github.com/gaqzi/bjornstack/bs/internal/retro"
	"github.com/gaqzi/bjornstack/bs/internal/tracker"
)

// version is written by the flake's build; a build without it, such as go
// build or go test, has this value.
var version = "unknown"

// prices are the list prices of the models, with the date they held.
//
//go:embed prices.json
var prices []byte

func main() {
	code, says := retro.Exit(run(context.Background()))
	_, _ = fmt.Fprint(os.Stderr, says)
	os.Exit(code)
}

func run(ctx context.Context) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find the current folder: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home folder: %w", err)
	}
	projects := filepath.Join(home, ".claude", "projects")
	archive := retro.Archive(os.Getenv("XDG_DATA_HOME"), home)

	// The dates of a report are those where it is made.
	command := retro.New(version, projects, archive, prices, tracker.New("bd"), clock.Clock{}, time.Local,
		os.Stdout, os.Stderr)

	return command.Run(ctx, dir, os.Args[1:])
}
