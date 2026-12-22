// Command shop serves price checks and totals orders.
//
// Usage: shop serve <addr>
//
//	shop total <order-dir> <order-id> <prices-url>
package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/checkout"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/orderfile"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/prices"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/web"
)

const timeout = 10 * time.Second

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	switch {
	case len(args) == 2 && args[0] == "serve":
		return serve(ctx, args[1])
	case len(args) == 4 && args[0] == "total":
		return total(ctx, args[1], args[2], args[3])
	default:
		return errors.New("usage: shop serve <addr> | total <order-dir> <order-id> <prices-url>")
	}
}

// serve prints the address it listens on, then serves until it fails.
func serve(ctx context.Context, addr string) error {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	if _, err := fmt.Fprintln(os.Stdout, listener.Addr()); err != nil {
		return fmt.Errorf("print the address %s: %w", listener.Addr(), err)
	}
	server := &http.Server{Handler: web.Handler{}, ReadHeaderTimeout: timeout}
	if err := server.Serve(listener); err != nil {
		return fmt.Errorf("serve on %s: %w", listener.Addr(), err)
	}
	return nil
}

// total prints what the order costs at the price service's prices.
func total(ctx context.Context, dir, id, pricesURL string) error {
	skus, err := orderfile.Repository{Dir: dir}.SKUs(id)
	if err != nil {
		return fmt.Errorf("load order %s from %s: %w", id, dir, err)
	}
	client := prices.New(&http.Client{Timeout: timeout}, pricesURL)
	cents, err := checkout.New(pricesFrom(client), order.Total).Total(ctx, orderOf(id, skus))
	if err != nil {
		return fmt.Errorf("total order %s at %s: %w", id, pricesURL, err)
	}
	if _, err := fmt.Fprintln(os.Stdout, cents); err != nil {
		return fmt.Errorf("print the total of order %s: %w", id, err)
	}
	return nil
}

// orderOf makes an order with one of each SKU listed.
func orderOf(id string, skus []string) order.Order {
	o := order.Order{ID: id}
	for _, sku := range skus {
		o.Lines = append(o.Lines, order.Line{SKU: sku, Qty: 1})
	}
	return o
}

// pricesFrom asks the client for the price of each of an order's SKUs.
func pricesFrom(client *prices.Client) func(context.Context, order.Order) (map[string]int, error) {
	return func(ctx context.Context, o order.Order) (map[string]int, error) {
		found := make(map[string]int, len(o.Lines))
		for _, line := range o.Lines {
			cents, err := client.Price(ctx, line.SKU)
			if err != nil {
				return nil, fmt.Errorf("price order %s: %w", o.ID, err)
			}
			found[line.SKU] = cents
		}
		return found, nil
	}
}
