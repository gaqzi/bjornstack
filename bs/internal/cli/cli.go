// Package cli is bs-mutate's command line.
package cli

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/listing"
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
// root.
type Mutate func(ctx context.Context, root string) ([]listing.Mutant, error)

// Command is bs-mutate.
type Command struct {
	mutate         Mutate
	version        string
	stdout, stderr io.Writer
}

// New returns bs-mutate as built from version, printing to stdout and
// stderr.
func New(mutate Mutate, version string, stdout, stderr io.Writer) *Command {
	return &Command{mutate: mutate, version: version, stdout: stdout, stderr: stderr}
}

// Run runs bs-mutate with args in the folder dir, which is absolute. It
// fails with ErrUsage for arguments it does not take, outside a module, and
// when Mutate does, printing no list then.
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
	}
	root, err := gomagi.ModuleRoot(dir)
	if err != nil {
		return fmt.Errorf("find the module of %s: %w", dir, err)
	}
	mutants, err := c.mutate(ctx, root)
	if err != nil {
		return err
	}

	return printTo(c.stdout, listing.Text(mutants))
}

func printTo(w io.Writer, text string) error {
	if _, err := io.WriteString(w, text); err != nil {
		return fmt.Errorf("print: %w", err)
	}

	return nil
}
