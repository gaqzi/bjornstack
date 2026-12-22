package order

import (
	"context"
	"fmt"
)

// Order is what a customer buys. Money is in cents.
type Order struct {
	ID            string
	Member        bool
	TotalCents    int
	DiscountCents int
}

// SaveFunc stores an order.
type SaveFunc func(ctx context.Context, o Order) error

// Place gives o the discount it has earned, saves it with save and
// returns the order saved.
func Place(ctx context.Context, save SaveFunc, o Order) (Order, error) {
	switch {
	case o.Member && o.TotalCents >= 100_000:
		o.DiscountCents = o.TotalCents * 15 / 100
	case o.Member:
		o.DiscountCents = o.TotalCents * 5 / 100
	case o.TotalCents >= 100_000:
		o.DiscountCents = o.TotalCents * 10 / 100
	default:
		o.DiscountCents = 0
	}
	if err := save(ctx, o); err != nil {
		return Order{}, fmt.Errorf("save order %q: %w", o.ID, err)
	}
	return o, nil
}
