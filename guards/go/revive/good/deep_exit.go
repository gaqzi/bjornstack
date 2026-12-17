// Rule: revive deep-exit. Catalog a-deep-exit.

package good

import (
	"fmt"
	"os"
)

// Open returns the failure for main to handle.
func Open(path string) (*os.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return f, nil
}
