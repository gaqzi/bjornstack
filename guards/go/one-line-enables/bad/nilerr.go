// Rule: nilerr. Catalog a-nilerr (T: fail-early-and-loud.md
// silent-default-substitution): never return nil while holding a non-nil
// error.

package bad

import "os"

// Size hides a stat failure as a zero size.
func Size(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, nil
	}
	return fi.Size(), nil
}
