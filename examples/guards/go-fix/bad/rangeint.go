// Rule: go fix modernizer "rangeint". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

// Total counts with a three-clause loop.
func Total(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		s += i
	}
	return s
}
