// Command bs-mutate lists the changed lines of Go where no test would
// notice a fault.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/gaqzi/bjornstack/bs/internal/cli"
	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/listing"
	"github.com/gaqzi/bjornstack/bs/internal/sandbox"
)

// The flake's build writes these; a build without it, such as go build or
// go test, has these values.
var (
	version    = "unknown"
	gomagiPath = "gomagi"
	bwrapPath  = "bwrap"
)

func main() {
	// A signal ends the run, and not the process, so that what the run made
	// is removed.
	stops := []os.Signal{syscall.SIGINT, syscall.SIGTERM}
	received := make(chan os.Signal, 1)
	signal.Notify(received, stops...)
	ctx, stop := signal.NotifyContext(context.Background(), stops...)
	err := run(ctx)
	stop()
	select {
	case got := <-received:
		if number, ok := got.(syscall.Signal); ok {
			os.Exit(128 + int(number))
		}
	default:
	}
	code, says := cli.Exit(err)
	_, _ = fmt.Fprint(os.Stderr, says)
	os.Exit(code)
}

func run(ctx context.Context) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("find the current folder: %w", err)
	}

	return cli.New(mutate, version, runtime.GOOS, os.Stdout, os.Stderr).Run(ctx, dir, os.Args[1:])
}

// mutate runs gomagi over the module in root and reads its report.
func mutate(ctx context.Context, root string) ([]listing.Mutant, []string, error) {
	report, notRun, err := gomagi.Report(ctx, sandbox.New(bwrapPath).Run, gomagiPath, root)
	if err != nil {
		return nil, nil, fmt.Errorf("mutate %s: %w", root, err)
	}
	mutants, err := gomagi.Read(report)
	if err != nil {
		return nil, nil, fmt.Errorf("mutate %s: %w", root, err)
	}

	return mutants, notRun, nil
}
