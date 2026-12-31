// Package cli is bs-mutate's command line.
package cli

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/listing"
	"github.com/gaqzi/bjornstack/bs/internal/module"
	"github.com/gaqzi/bjornstack/bs/internal/sandbox"
)

const usage = `usage: bs-mutate [--version | --help]

Lists the changed lines of Go where no test would notice a fault. Run it
inside a Go module: it makes mutants of the lines that differ from HEAD,
new files included, and lists each line with one that no test caught. A
mutant is one small change to a line of code, made to see whether a test
notices. It is caught when a test fails because of it or the tests do not
end in time. The kind of a mutant is what was done to the line.

No line is mutated in a file the build leaves out (build tags), in a
generated or a cgo file, in a file with //line directives, or in code
marked //gomagi:ignore.

  --version  print the commit bs-mutate was built from
  --help     print this help
`

// ErrUsage says that the arguments are not ones bs-mutate takes; Run has
// then already printed how to run it.
var ErrUsage = errors.New("usage")

// Mutate makes and runs the mutants of the changed lines of the module in
// root. It also returns the names of those whose tests did not run.
type Mutate func(ctx context.Context, root string) (mutants []listing.Mutant, notRun []string, err error)

// macError says that a Mac has no way to close off the tests. It ends with a
// period, as what bs-mutate prints is two sentences.
type macError struct{}

func (macError) Error() string {
	return "cannot run on a Mac yet: mutated code can only be closed off on Linux. Build bs-fsc8 first."
}

// Command is bs-mutate.
type Command struct {
	mutate         Mutate
	version, goos  string
	stdout, stderr io.Writer
}

// New returns bs-mutate as built from version for the system goos, as
// runtime.GOOS names it, printing to stdout and stderr.
func New(mutate Mutate, version, goos string, stdout, stderr io.Writer) *Command {
	return &Command{mutate: mutate, version: version, goos: goos, stdout: stdout, stderr: stderr}
}

// Run runs bs-mutate with args in the folder dir, which is absolute. It
// fails with ErrUsage for arguments it does not take, on a Mac, outside a
// module, and when Mutate does, printing no list then. When Mutate could not
// close off the tests, the error is its *sandbox.SetupError alone.
func (c *Command) Run(ctx context.Context, dir string, args []string) error {
	flags := flag.NewFlagSet("bs-mutate", flag.ContinueOnError)
	flags.SetOutput(c.stderr)
	flags.Usage = func() {}
	version := flags.Bool("version", false, "")
	switch err := flags.Parse(args); {
	case errors.Is(err, flag.ErrHelp):
		return printTo(c.stdout, usage)
	case err != nil || flags.NArg() > 0:
		return cmp.Or(printTo(c.stderr, usage), ErrUsage)
	case *version:
		return printTo(c.stdout, "bs-mutate "+c.version+"\n")
	case c.goos == "darwin":
		return macError{}
	}
	// Its errors are the words for what is missing.
	root, err := module.Find(ctx, dir)
	if err != nil {
		return err
	}
	mutants, notRun, err := c.mutate(ctx, root)
	// Why nothing was checked is said by itself, without what was being
	// done.
	if setup, ok := errors.AsType[*sandbox.SetupError](err); ok {
		return setup
	}
	if failed, ok := errors.AsType[*gomagi.RunError](err); ok {
		return failed
	}
	if err != nil {
		return err
	}

	if err := printTo(c.stdout, listing.Text(mutants)); err != nil {
		return err
	}
	var warnings strings.Builder
	for _, name := range notRun {
		fmt.Fprintf(&warnings,
			"bs-mutate: the tests of %s did not run, so a listed line may be one they would catch.\n", name)
	}

	return printTo(c.stderr, warnings.String())
}

func printTo(w io.Writer, text string) error {
	if _, err := io.WriteString(w, text); err != nil {
		return fmt.Errorf("print: %w", err)
	}

	return nil
}
