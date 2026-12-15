// Rule: revive deep-exit. Catalog a-deep-exit (go.md layout-cmd:162,
// fail-loud:853): only main ends the program.

package bad

import (
	"log"
	"os"
)

// MustOpen ends the program from library code.
func MustOpen(path string) *os.File {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	return f
}
