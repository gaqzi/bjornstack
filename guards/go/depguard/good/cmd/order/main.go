// Command order validates an order of the items given as arguments.
package main

import (
	"fmt"
	"os"

	"github.com/gaqzi/bjornstack/guards/go/depguard/good"
)

func main() {
	o := good.NewOrder()
	o.Items = os.Args[1:]
	if err := good.Validate(o); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := fmt.Fprintf(os.Stdout, "valid order with %d items\n", len(o.Items)); err != nil {
		os.Exit(1)
	}
}
