// Command price prints a net amount with VAT added.
//
// Usage: price <net-cents> <vat-basis-points>
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/gaqzi/bjornstack/guards/go/conv-cover-script/good/price"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: price <net-cents> <vat-basis-points>")
	}
	netCents, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("parse net cents %q: %w", args[0], err)
	}
	vatBasisPoints, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("parse VAT basis points %q: %w", args[1], err)
	}
	_, err = fmt.Fprintln(os.Stdout, price.Gross(netCents, vatBasisPoints))
	if err != nil {
		return fmt.Errorf("print the gross price: %w", err)
	}
	return nil
}
