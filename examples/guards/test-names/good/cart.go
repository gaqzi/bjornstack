// Package good follows languages/go.md test-names (catalog row
// b-test-names, docs/guards/go-catalog.md) in its test file.
package good

// Cart holds line item prices in cents.
type Cart struct{ Prices []int }

// Total sums the prices.
func (c Cart) Total() int {
	sum := 0
	for _, p := range c.Prices {
		sum += p
	}
	return sum
}
