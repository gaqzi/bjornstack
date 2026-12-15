// Rule: nilerr. Catalog a-nilerr (T: fail-early-and-loud.md
// silent-default-substitution).

package good

import (
	"fmt"
	"os"
)

// Size returns the stat failure.
func Size(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, fmt.Errorf("size of %s: %w", path, err)
	}
	return fi.Size(), nil
}
