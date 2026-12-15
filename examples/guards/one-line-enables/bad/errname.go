// Rule: errname. Catalog a-errname (go.md err-identity:300): a sentinel
// is named Err..., an error type ...Error.

package bad

import "errors"

// NotFound is a sentinel without the Err prefix.
var NotFound = errors.New("not found")

// Invalid is an error type without the Error suffix.
type Invalid struct{ Field string }

func (e *Invalid) Error() string { return "invalid " + e.Field }
