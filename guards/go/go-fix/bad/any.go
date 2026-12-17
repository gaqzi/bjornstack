// Rule: go fix modernizer "any". Catalog a-go-fix (go.md tool-guards:78,
// modern-forms:1307).

package bad

// Keys takes interface{} where any is the modern spelling.
func Keys(m map[string]interface{}) int { return len(m) }
