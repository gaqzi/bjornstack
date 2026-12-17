// Rule: goimports (formatter). Catalog a-golangci-core (go.md
// tool-guards:68).

package good

import (
	"fmt"
	"strings"
)

// Join trims a and prints it beside b.
func Join(a, b string) string {
	return fmt.Sprint(strings.TrimSpace(a), b)
}
