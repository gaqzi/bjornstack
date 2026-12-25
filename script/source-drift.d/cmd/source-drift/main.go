// Command source-drift flags the rules of go.md whose cited source changed
// since its pinned commit. It takes the path of go.md, and exits 1 when a rule
// is flagged or a source could not be checked.
//
// SOURCE_DRIFT_GITHUB_API and SOURCE_DRIFT_GIT_BASE override where sources are
// read from, and GITHUB_TOKEN is sent to the API when set.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gaqzi/bjornstack/script/source-drift/internal/drift"
	"github.com/gaqzi/bjornstack/script/source-drift/internal/gomd"
)

// errDrifted says that the report already tells what is wrong.
var errDrifted = errors.New("a rule is flagged or a source was not checked")

func main() {
	err := run(context.Background(), os.Args[1:], os.Environ(), os.Stdout, os.Stderr)
	if err == nil {
		return
	}
	if !errors.Is(err, errDrifted) {
		fmt.Fprintf(os.Stderr, "source-drift: %v\n", err)
	}
	os.Exit(1)
}

func run(ctx context.Context, args, environ []string, stdout, stderr io.Writer) (err error) {
	if len(args) != 1 {
		return fmt.Errorf("want the path of go.md, got %d arguments", len(args))
	}
	md, err := os.ReadFile(args[0])
	if err != nil {
		return fmt.Errorf("read go.md: %w", err)
	}
	table, err := gomd.Sources(string(md))
	if err != nil {
		return fmt.Errorf("read the Sources table: %w", err)
	}
	citations, listed, err := drift.Plan(gomd.Rules(string(md)), table)
	if err != nil {
		return err // printed as is: "no Sources row for <key>"
	}
	clones, err := os.MkdirTemp("", "source-drift-")
	if err != nil {
		return fmt.Errorf("make a directory for clones: %w", err)
	}
	defer func() {
		if removeErr := os.RemoveAll(clones); removeErr != nil {
			err = errors.Join(err, fmt.Errorf("remove the clones in %s: %w", clones, removeErr))
		}
	}()

	flagged, failures := drift.NewChecker(sources(environ, clones)).Check(ctx, citations)

	if err := write(stdout, report(flagged, listed)); err != nil {
		return fmt.Errorf("write the report: %w", err)
	}
	for _, failure := range failures {
		if _, err := fmt.Fprintf(stderr, "source-drift: %v\n", failure); err != nil {
			return fmt.Errorf("write the failure %q: %w", failure, err)
		}
	}
	if len(flagged) > 0 || len(failures) > 0 {
		return errDrifted
	}
	return nil
}

// sources compares a repository on GitHub through its API and any other
// through git.
func sources(environ []string, clones string) drift.Compare {
	env := map[string]string{}
	for _, entry := range environ {
		name, value, _ := strings.Cut(entry, "=")
		env[name] = value
	}
	github := drift.NewGitHub(
		&http.Client{Timeout: time.Minute},
		cmp.Or(env["SOURCE_DRIFT_GITHUB_API"], "https://api.github.com"),
		env["GITHUB_TOKEN"],
	)
	git := drift.NewGit(cmp.Or(env["SOURCE_DRIFT_GIT_BASE"], "https://go.googlesource.com"), clones, environ)
	return func(ctx context.Context, repo, pin string) (drift.Comparison, error) {
		if strings.HasPrefix(repo, "github.com/") {
			return github.Compare(ctx, repo, pin)
		}
		return git.Compare(ctx, repo, pin)
	}
}

func report(flagged []string, listed []gomd.Row) []string {
	lines := flagged
	for _, row := range listed {
		lines = append(lines, fmt.Sprintf("not checked: %s: %s", row.KeyCell, row.PinCell))
	}
	return lines
}

func write(w io.Writer, lines []string) error {
	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return fmt.Errorf("line %q: %w", line, err)
		}
	}
	return nil
}
