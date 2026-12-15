// Package cart sums a shopping cart.
package cart

// Cart holds line totals in cents.
type Cart struct {
	lines []int
}

// New returns an empty cart.
func New() *Cart { return &Cart{} }

// Add adds a line of qty items at price cents each.
func (c *Cart) Add(price, qty int) { c.lines = append(c.lines, price*qty) }

// Total returns the sum of the lines in cents.
func (c *Cart) Total() int {
	sum := 0
	for _, l := range c.lines {
		sum += l
	}
	return sum
}

// Lines returns the number of lines.
//
// Flagged: pkg-internal ("never export it for the test"), catalog row
// c-export-for-test (convention v-external-tests). The shop never
// calls it; it was exported so cart_test could count lines.
func (c *Cart) Lines() int { return len(c.lines) }

// Discount returns the cents taken off a total.
//
// Flagged: pkg-internal, catalog row c-export-for-test. Exported so
// the test could check the rule directly; Total does not use it yet.
func Discount(total int) int { return total / 10 }
