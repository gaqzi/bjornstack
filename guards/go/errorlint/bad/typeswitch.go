// Rule: errorlint asserts (type switch). Catalog a-errorlint (go.md
// err-compare:1215): use errors.As, never a type switch on an error.

package bad

import "io/fs"

// Kind misses a *fs.PathError once it is wrapped.
func Kind() string {
	switch lookup().(type) {
	case *fs.PathError:
		return "path"
	default:
		return "other"
	}
}
