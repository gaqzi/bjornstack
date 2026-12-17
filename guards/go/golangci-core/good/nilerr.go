// Rule: nilerr. Catalog a-golangci-core (go.md tool-guards:68).

package good

import (
	"fmt"
	"strconv"
)

// Port parses s and returns the parse failure.
func Port(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	return n, nil
}
