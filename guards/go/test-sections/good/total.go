// Package good has tests that separate setup, action and assertion
// with blank lines only, which check.sh accepts.
package good

// Total adds the prices.
func Total(prices []int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
