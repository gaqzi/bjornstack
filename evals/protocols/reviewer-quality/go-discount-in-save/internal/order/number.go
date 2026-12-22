// Package order holds what the shop knows of an order.
package order

import "fmt"

// Number returns the number printed on an order, such as ORD-0042.
func Number(sequence int) string {
	return fmt.Sprintf("ORD-%04d", sequence)
}
