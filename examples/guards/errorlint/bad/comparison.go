// Rule: errorlint comparison. Catalog a-errorlint (go.md err-compare:1215;
// S: failure-identity.md compare-identity-not-text): compare with
// errors.Is, never ==.

package bad

// Missing misses ErrNotFound once it is wrapped.
func Missing() bool {
	return lookup() == ErrNotFound
}
