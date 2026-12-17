// Rule: go fix modernizer "minmax". Catalog a-go-fix (go.md
// modern-forms:1307).

package bad

// Larger picks the larger with if/else.
func Larger(a, b int) int {
	x := a
	if b > a {
		x = b
	}
	return x
}
