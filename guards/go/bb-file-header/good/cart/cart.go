// Package cart holds the checkout rules the black-box tests in
// good/internal/test drive.
package cart

// Total sums prices in cents.
func Total(prices ...int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
