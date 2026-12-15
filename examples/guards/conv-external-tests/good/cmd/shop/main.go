// Command shop prints a cart's total.
package main

import (
	"fmt"

	"example.com/guards/conv-external-tests/good/cart"
)

func main() {
	c := cart.New()
	c.Add(250, 2)
	fmt.Println(c.Total())
}
