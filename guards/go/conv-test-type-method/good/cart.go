// Package good sums a shopping cart.
package good

// Cart holds line totals in cents.
type Cart struct{ Lines []int }

// Total returns the sum of the lines in cents.
func (c Cart) Total() int {
	sum := 0
	for _, l := range c.Lines {
		sum += l
	}
	return sum
}
