// Package checkout prices and places orders. It is not a domain of its
// own: it coordinates order and prices.
package checkout

import (
	"context"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
)

type pricer func(ctx context.Context, o order.Order) (map[string]int, error)

// Checkout prices an order.
//
//bs:coordinator
type Checkout struct {
	prices pricer
	total  func(order.Order, map[string]int) int
}

// New returns a Checkout.
func New(prices pricer, total func(order.Order, map[string]int) int) *Checkout {
	return &Checkout{prices: prices, total: total}
}

// Total prices every line of o.
func (c *Checkout) Total(ctx context.Context, o order.Order) (int, error) {
	if err := order.Validate(o); err != nil {
		return 0, err
	}
	prices, err := c.prices(ctx, o)
	if err != nil {
		return 0, err
	}
	return c.total(o, prices), nil
}
