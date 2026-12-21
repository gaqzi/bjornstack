// Package checkout prices and places orders.
//
//bs:domain
package checkout

import (
	"context"

	// Rule: strategies/domain-first-packaging.md
	// no-sibling-domain-imports; catalog row a-sibling-domains, fed by
	// //bs:domain. checkout and order are both domains.
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/bad/prices"
)

// discountPercent is a hidden collaborator: a package-level var a
// coordinator reads (languages/go.md coord-globals; catalog row
// c-coord-globals).
var discountPercent = 10

// Checkout prices an order.
//
//bs:coordinator
type Checkout struct {
	// Rule: languages/go.md coord-doubles; catalog row c-coord-doubles.
	// A concrete client cannot be replaced by a double.
	prices *prices.Client
}

// New returns a Checkout.
func New(p *prices.Client) *Checkout { return &Checkout{prices: p} }

// Total prices every line of o.
func (c *Checkout) Total(ctx context.Context, o order.Order) (int, error) {
	if err := order.Validate(o); err != nil {
		return 0, err
	}
	total := 0
	// Rule: languages/go.md coord-logic; catalog row c-coord-logic. The
	// loop and the discount branch are computation inside a coordinator.
	for _, l := range o.Lines {
		p, err := c.prices.Price(ctx, l.SKU)
		if err != nil {
			return 0, err
		}
		total += p * l.Qty
	}
	if total > 10000 {
		total -= total * discountPercent / 100
	}
	return total, nil
}
