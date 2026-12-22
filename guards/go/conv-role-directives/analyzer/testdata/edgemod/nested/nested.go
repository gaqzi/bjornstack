// Package nested is a module of its own, in a directory below this
// module's.
package nested

import "errors"

// ErrLocked is not this module's.
var ErrLocked = errors.New("locked")

// LockError is not this module's.
type LockError struct{}

func (LockError) Error() string { return "lock" }
