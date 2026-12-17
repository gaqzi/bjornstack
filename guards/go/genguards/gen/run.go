// Package gen regenerates the guard READMEs, the index and the catalog links.
package gen

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Run regenerates the generated blocks of every guard README under the
// guards directory (-dir), the index README.md and the links in
// catalog.md, and returns the exit status: 0 when all is written (with
// --check: when nothing differs), 1 when a file differs under --check
// or a guard fails its checks, 2 on a usage, I/O or parse error.
func Run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("dir", ".", "the guards/go directory")
	check := flags.Bool("check", false, "write nothing; name the files that differ")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "generate: unexpected arguments %q\n", flags.Args())
		return 2
	}
	abs, err := filepath.Abs(*dir)
	if err != nil {
		fmt.Fprintf(stderr, "generate: resolving -dir %q: %v\n", *dir, err)
		return 2
	}
	files, failures, err := plan(abs)
	if err != nil {
		fmt.Fprintf(stderr, "generate: %v\n", err)
		return 2
	}
	status := 0
	for _, f := range files {
		if f.text == f.old {
			continue
		}
		if *check {
			fmt.Fprintf(stdout, "differs: %s\n", f.rel)
			status = 1
			continue
		}
		if err := os.WriteFile(filepath.Join(abs, f.rel), []byte(f.text), 0o644); err != nil {
			fmt.Fprintf(stderr, "generate: writing %s: %v\n", f.rel, err)
			return 2
		}
	}
	for _, line := range failures {
		fmt.Fprintln(stdout, line)
		status = 1
	}
	return status
}
