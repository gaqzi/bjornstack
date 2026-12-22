// Package shopping is another module, whose path starts with the text
// of this module's path without being below it.
package shopping

import "errors"

// ErrEmpty is not this module's.
var ErrEmpty = errors.New("empty")

// CartError is not this module's.
type CartError struct{}

func (CartError) Error() string { return "cart" }
