// Shared declarations for the examples in this package.

package good

import (
	"errors"
	"io/fs"
)

// ErrNotFound reports a missing record.
var ErrNotFound = errors.New("not found")

// lookup stands in for a call that returns a wrapped error.
func lookup() error { return &fs.PathError{Op: "open", Path: "x", Err: ErrNotFound} }
