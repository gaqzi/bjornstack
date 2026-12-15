// Rule: staticcheck (SA4006). Catalog a-golangci-core (go.md
// tool-guards:68).

package good

import "strings"

// Upper trims s and upper-cases the result.
func Upper(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}
