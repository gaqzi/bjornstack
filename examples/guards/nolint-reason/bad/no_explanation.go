// Rule: nolintlint require-explanation. Catalog a-nolint-reason (T:
// practicality-beats-purity.md undocumented-deviation): a deviation
// names its reason.

package bad

import "os"

// Remove drops the error with no reason given.
func Remove(path string) {
	os.Remove(path) //nolint:errcheck
}
