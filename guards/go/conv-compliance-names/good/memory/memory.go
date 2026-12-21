// Package memory keeps orders in memory.
package memory

import (
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
)

// Repository keeps orders in a map. It is not safe for concurrent use.
type Repository struct{ orders map[string]order.Order }

// NewRepository returns an empty Repository.
func NewRepository() *Repository { return &Repository{orders: map[string]order.Order{}} }

// Save stores o, replacing an order with the same ID.
func (r *Repository) Save(o order.Order) error { r.orders[o.ID] = o; return nil }

// Get returns the order with the id, or order.ErrNotFound.
func (r *Repository) Get(id string) (order.Order, error) {
	o, ok := r.orders[id]
	if !ok {
		return order.Order{}, fmt.Errorf("get %s: %w", id, order.ErrNotFound)
	}
	return o, nil
}

// Notifier records the orders it was told about.
type Notifier struct{ Sent []string }

// Notify records o's ID.
func (n *Notifier) Notify(o order.Order) error { n.Sent = append(n.Sent, o.ID); return nil }
