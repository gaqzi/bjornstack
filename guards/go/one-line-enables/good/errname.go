// Rule: errname. Catalog a-errname (go.md err-identity:300).

package good

import "errors"

// ErrNotFound reports a missing record.
var ErrNotFound = errors.New("not found")

// InvalidError reports a field that failed validation.
type InvalidError struct{ Field string }

func (e *InvalidError) Error() string { return "invalid " + e.Field }
