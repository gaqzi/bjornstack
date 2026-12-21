// Command checkout prints the total, in cents, of the prices given as
// arguments.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/gaqzi/bjornstack/guards/go/bb-file-header/good/cart"
)

func main() {
	prices := make([]int, 0, len(os.Args)-1)
	for _, arg := range os.Args[1:] {
		price, err := strconv.Atoi(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "checkout: price %q is not a whole number of cents\n", arg)
			os.Exit(2)
		}
		prices = append(prices, price)
	}
	if _, err := fmt.Fprintln(os.Stdout, cart.Total(prices...)); err != nil {
		os.Exit(1)
	}
}
