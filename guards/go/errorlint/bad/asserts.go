// Rule: errorlint asserts (type assertion). Catalog a-errorlint (go.md
// err-compare:1215): use errors.As, never a type assertion on an error.

package bad

import "io/fs"

// Path misses a *fs.PathError once it is wrapped.
func Path() string {
	if pe, ok := lookup().(*fs.PathError); ok {
		return pe.Path
	}
	return ""
}
