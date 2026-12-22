// Package a holds a shared double.
package a

import "context"

// Carts is a double of the cart getter.
type Carts struct{}

// Cart reads nothing.
func (Carts) Cart(context.Context, string) (int, error) { return 0, nil }
