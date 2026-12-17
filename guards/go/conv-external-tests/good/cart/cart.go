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

// Total returns the sum of the lines in cents, less a tenth.
func (c *Cart) Total() int {
	sum := 0
	for _, l := range c.lines {
		sum += l
	}
	return sum - discount(sum)
}

// discount stays unexported: the test reaches it through Total.
func discount(total int) int { return total / 10 }
