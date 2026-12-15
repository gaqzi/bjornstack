// Rule: errcheck with check-blank. Catalog a-errcheck (go.md
// err-check:1230).

package good

import (
	"errors"
	"os"
)

// Clean returns the first error and drops the second with a reason.
func Clean(a, b string) error {
	if err := os.Remove(a); err != nil {
		return err
	}
	_ = os.Remove(b) //nolint:errcheck // b is a lock file another run may already have removed
	return nil
}

// CleanBoth returns both errors.
func CleanBoth(a, b string) error {
	return errors.Join(os.Remove(a), os.Remove(b))
}
