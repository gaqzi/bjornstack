// Command serve defines kebab-case flags in package main and passes the
// values on as arguments.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/flag-names/good/internal/retry"
)

func main() {
	maxRetries := flag.Int("max-retries", 3, "retries before giving up")
	var timeout time.Duration
	flag.DurationVar(&timeout, "request-timeout", time.Second, "per-request timeout")

	fs := flag.NewFlagSet("migrate", flag.ExitOnError)
	dryRun := fs.Bool("dry-run", false, "print the plan only")

	flag.Parse()
	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if _, err := fmt.Fprintln(os.Stdout, retry.Policy{Attempts: *maxRetries, Timeout: timeout}, *dryRun); err != nil {
		os.Exit(1)
	}
}
