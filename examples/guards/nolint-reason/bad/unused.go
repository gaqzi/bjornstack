// Rule: nolintlint allow-unused: false. Catalog a-nolint-reason (T:
// practicality-beats-purity.md undocumented-deviation): a directive
// that silences nothing is removed.

package bad

// Double has a nolint directive for a problem that is not there.
func Double(n int) int {
	return n * 2 //nolint:errcheck // nothing here returns an error
}
