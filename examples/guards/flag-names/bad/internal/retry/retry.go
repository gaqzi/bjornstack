// Package retry defines a global flag and reads flag.CommandLine:
// b-flags-in-main (docs/guards/go-catalog.md; languages/go.md
// coord-globals).
package retry

import "flag"

var attempts = flag.Int("retry-attempts", 3, "attempts per call")

// Attempts returns the configured number of attempts.
func Attempts() int {
	if !flag.CommandLine.Parsed() {
		return 1
	}
	return *attempts
}
