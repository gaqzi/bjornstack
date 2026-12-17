// Package pricing starts no goroutine, so check.sh asks nothing of its
// tests.
package pricing

// Total adds the prices.
func Total(prices []int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
