// Package bad breaks languages/go.md test-names (catalog row
// b-test-names, docs/guards/go-catalog.md) in its test file.
package bad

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
