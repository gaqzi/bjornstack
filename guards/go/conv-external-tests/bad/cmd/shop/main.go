// Command shop prints a cart's total.
package main

import (
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/bad/cart"
)

func main() {
	c := cart.New()
	c.Add(250, 2)
	fmt.Println(c.Total())
}
