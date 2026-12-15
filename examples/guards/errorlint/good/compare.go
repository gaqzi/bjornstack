// Rule: errorlint comparison and asserts. Catalog a-errorlint (go.md
// err-compare:1215).

// Package good compares and asserts errors the way errorlint wants.
package good

import (
	"errors"
	"fmt"
	"io/fs"
)

// Missing matches ErrNotFound anywhere in the chain.
func Missing() bool {
	return errors.Is(lookup(), ErrNotFound)
}

// Path finds a *fs.PathError anywhere in the chain.
func Path() string {
	if pe, ok := errors.AsType[*fs.PathError](lookup()); ok {
		return pe.Path
	}
	return ""
}

// Kind classifies with errors.AsType instead of a type switch.
func Kind() string {
	if _, ok := errors.AsType[*fs.PathError](lookup()); ok {
		return "path"
	}
	return "other"
}

// AtEdge formats with %v on purpose (go.md err-wrap-verb); errorf: false
// leaves it alone.
func AtEdge() error {
	return fmt.Errorf("load: %v", lookup())
}
