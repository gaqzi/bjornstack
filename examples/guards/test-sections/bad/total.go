// Package bad has tests whose comments name test sections, which
// check.sh flags (b-test-sections, docs/guards/go-catalog.md;
// languages/go.md test-body-sections).
package bad

// Total adds the prices.
func Total(prices []int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
