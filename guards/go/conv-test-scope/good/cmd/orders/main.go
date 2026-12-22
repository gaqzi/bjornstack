// Command orders creates and counts orders.
//
// Usage: orders <dir> create <tenant> <id> <cents>
//
//	orders <dir> count <tenant>
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/orders"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 5 && args[1] == "create":
		cents, err := strconv.ParseInt(args[4], 10, 64)
		if err != nil {
			return fmt.Errorf("parse cents: %w", err)
		}
		return orders.Store{Dir: args[0]}.Create(orders.Order{Tenant: args[2], ID: args[3], Cents: cents})
	case len(args) == 3 && args[1] == "count":
		n, err := orders.Store{Dir: args[0]}.Count(args[2])
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(os.Stdout, n)
		return err
	default:
		return errors.New("usage: orders <dir> create <tenant> <id> <cents> | count <tenant>")
	}
}
