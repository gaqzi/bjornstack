// Package shop is another major version, a module of its own below this
// module's path.
package shop

import "errors"

// ErrClosed is not this module's.
var ErrClosed = errors.New("closed")

// CloseError is not this module's.
type CloseError struct{}

func (CloseError) Error() string { return "close" }
