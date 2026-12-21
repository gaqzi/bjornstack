// Command shop prints a cart's total.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/cart"
)

func main() {
	c := cart.New()
	c.Add(250, 2)
	if _, err := fmt.Fprintln(os.Stdout, c.Total()); err != nil {
		os.Exit(1)
	}
}
