// Rule: goimports (formatter). Catalog a-golangci-core (go.md
// tool-guards:68): imports grouped and sorted, code gofmt-clean.

package bad

import (
	"strings"
	"fmt"
)

// Join is badly formatted and its imports are out of order.
func Join(a, b string) string {
	return fmt.Sprint(strings.TrimSpace(a),   b)
}
