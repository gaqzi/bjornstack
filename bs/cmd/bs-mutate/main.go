// Command bs-mutate lists the changed lines of Go where no test would
// notice a fault.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/bs/internal/cli"
	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/listing"
)

// The flake's build writes these; a build without it, such as go build or
// go test, has these values.
var (
	version    = "unknown"
	gomagiPath = "gomagi"
)

func main() {
	err := run(context.Background())
	switch {
	case errors.Is(err, cli.ErrUsage):
		os.Exit(2)
	case err != nil:
		_, _ = fmt.Fprintf(os.Stderr, "bs-mutate: %s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find the current folder: %w", err)
	}

	return cli.New(mutate, version, os.Stdout, os.Stderr).Run(ctx, dir, os.Args[1:])
}

// mutate runs gomagi over the module in root and reads its report.
func mutate(ctx context.Context, root string) ([]listing.Mutant, error) {
	report, err := gomagi.Report(ctx, gomagiPath, root)
	if err != nil {
		return nil, fmt.Errorf("mutate %s: %w", root, err)
	}
	mutants, err := gomagi.Read(report)
	if err != nil {
		return nil, fmt.Errorf("mutate %s: %w", root, err)
	}

	return mutants, nil
}
