// Rule: go fix modernizer "slicescontains". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

// Has loops where slices.Contains says it.
func Has(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
