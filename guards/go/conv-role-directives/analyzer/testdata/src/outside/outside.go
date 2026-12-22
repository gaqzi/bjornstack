// Package outside is not the package under analysis.
package outside

import "errors"

// ErrGone is another package's sentinel.
var ErrGone = errors.New("gone")
