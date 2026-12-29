package main

import (
	"fmt"
	"io"
)

const usage = `bs-guards-go runs the bjornstack Go guards.

Commands:
  check             run every guard that does not run the tests again
  ci                run what check runs, then tz-matrix and shuffle
  agreed-deviation  check that each nolint deviation names an agreement
  -version          print the version of this binary

"bs-guards-go <command> -h" tells more about check, ci and agreed-deviation.

"bs-guards-go [-flag] [package]" runs the analyzers alone, and
"bs-guards-go help" lists them.

`

// runUsage prints the usage when args ask for it or are empty. done says
// that nothing is left to do and code is the exit code; otherwise args, "help"
// among them, are still the multichecker's to handle.
func runUsage(args []string, stdout, stderr io.Writer) (code int, done bool) {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 1, true
	}
	if args[0] == "-help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(stdout, usage)
		return 0, true
	}
	if len(args) == 1 && args[0] == "help" {
		fmt.Fprint(stdout, usage)
	}
	return 0, false
}
