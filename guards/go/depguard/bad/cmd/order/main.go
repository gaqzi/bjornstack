// Breaks pkg-internal: production code imports a test helper (depguard rule production-no-testsetup).
// Source go.md pkg-internal.

// Command order validates an order of the helper's items.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/depguard/bad/internal/testsetup"
)

func main() {
	if _, err := fmt.Fprintln(os.Stdout, testsetup.Order().Items); err != nil {
		os.Exit(1)
	}
}
