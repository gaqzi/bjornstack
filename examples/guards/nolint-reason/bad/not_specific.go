// Rule: nolintlint require-specific. Catalog a-nolint-reason (T:
// practicality-beats-purity.md undocumented-deviation): a deviation is
// scoped to the linter it silences.

package bad

import "os"

// Unset silences every linter on the line, not just errcheck.
func Unset(key string) {
	os.Unsetenv(key) //nolint // the key may not be set
}
