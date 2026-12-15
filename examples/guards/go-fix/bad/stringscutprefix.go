// Rule: go fix modernizer "stringscutprefix". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

import "strings"

// Path strips a prefix with HasPrefix and TrimPrefix.
func Path(s string) string {
	if strings.HasPrefix(s, "/api") {
		return strings.TrimPrefix(s, "/api")
	}
	return s
}
