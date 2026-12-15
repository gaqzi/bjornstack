// Rule: errcheck. Catalog a-golangci-core (go.md tool-guards:68): every
// returned error is checked.

package bad

import "os"

// Remove deletes path and drops the error.
func Remove(path string) {
	os.Remove(path)
}
