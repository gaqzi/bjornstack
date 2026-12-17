// Rule: errcheck. Catalog a-golangci-core (go.md tool-guards:68).

package good

import "os"

// Remove deletes path and returns the error.
func Remove(path string) error {
	return os.Remove(path)
}
