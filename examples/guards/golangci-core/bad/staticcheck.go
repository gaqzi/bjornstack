// Rule: staticcheck (SA4006, a value assigned and never used). Catalog
// a-golangci-core (go.md tool-guards:68).

package bad

import "strings"

// Upper overwrites its first result before reading it.
func Upper(s string) string {
	out := strings.TrimSpace(s)
	out = strings.ToUpper(s)
	return out
}
