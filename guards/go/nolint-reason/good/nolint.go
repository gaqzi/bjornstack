// Rule: nolintlint (require-explanation, require-specific,
// allow-unused: false). Catalog a-nolint-reason.

// Package good carries only nolint directives that name a linter and a
// reason.
package good

import "os"

// Remove deletes a scratch file; a leftover file is harmless, so the
// error is dropped with the linter named and the reason stated.
func Remove(path string) {
	os.Remove(path) //nolint:errcheck // a leftover scratch file is harmless
}

// Unset returns the error instead of silencing it.
func Unset(key string) error {
	return os.Unsetenv(key)
}

// Double needs no directive.
func Double(n int) int {
	return n * 2
}
