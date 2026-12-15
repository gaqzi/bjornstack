// Command serve defines flags whose names are not kebab-case:
// b-flag-names (docs/guards/go-catalog.md; languages/go.md flag-names).
package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	maxRetries := flag.Int("maxRetries", 3, "retries before giving up")
	var timeout time.Duration
	flag.DurationVar(&timeout, "request_timeout", time.Second, "per-request timeout")

	fs := flag.NewFlagSet("migrate", flag.ExitOnError)
	dryRun := fs.Bool("DryRun", false, "print the plan only")

	flag.Parse()
	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	fmt.Println(*maxRetries, timeout, *dryRun)
}
