package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/gaqzi/bjornstack/guards/go/conv-agreed-deviation/agreeddeviation"
	"github.com/gaqzi/bjornstack/guards/go/conv-conventions-record/record"
)

const agreedDeviationUsage = `Usage: bs-guards-go agreed-deviation [-h|--help] [dir]   (default .)

Checks that every //nolint:<linters> under dir, except one naming only
errcheck, carries "(agreed <name>)" in its reason, and that
<dir>/.bjornstack/conventions.md holds a "- deviation: <name>" entry for
<name>. A missing record counts as no entries. Directories that start
with a dot, vendor and node_modules are skipped.

Exit: 0 when clean, 1 when a nolint has no agreement, 2 when the record
or a file cannot be read.
`

// runAgreedDeviation is the agreed-deviation subcommand: args are what
// follows it. It returns the process exit code.
func runAgreedDeviation(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprint(stdout, agreedDeviationUsage)
		return 0
	}
	dir := "."
	if len(args) > 0 {
		dir = args[0]
	}

	var agreed []string
	path := filepath.Join(dir, conventionsRecord)
	text, err := os.ReadFile(path)
	switch {
	case err == nil:
		agreed = record.Subjects(string(text), "deviation")
	case !errors.Is(err, fs.ErrNotExist):
		fmt.Fprintf(stderr, "agreed-deviation: reading the conventions record: %v\n", err)
		return 2
	}

	findings, err := agreeddeviation.CheckDir(dir, agreed)
	if err != nil {
		fmt.Fprintf(stderr, "agreed-deviation: %v\n", err)
		return 2
	}
	for _, f := range findings {
		fmt.Fprintln(stdout, f)
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}
