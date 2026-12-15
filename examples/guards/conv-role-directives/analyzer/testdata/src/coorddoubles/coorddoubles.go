// Package coorddoubles holds a coordinator with a concrete
// collaborator.
package coorddoubles

import (
	"context"
	"time"
)

type cartGetter interface {
	Cart(ctx context.Context, id string) (int, error)
}

// Store is a concrete collaborator.
type Store struct{}

// NewStore returns a store.
func NewStore() *Store { return &Store{} }

// Checkout coordinates a checkout.
//
//bs:coordinator
type Checkout struct {
	carts    cartGetter
	total    func(int) (int, error)
	currency string
	timeout  time.Duration
	store    *Store         // want `coordinator Checkout field store has concrete type \*Store`
	byID     map[string]int // want `coordinator Checkout field byID has concrete type map\[string\]int`
}

// DBCarts reads carts from the database.
type DBCarts struct{}

// Cart reads a cart.
func (DBCarts) Cart(context.Context, string) (int, error) { return 0, nil }

// NewCheckout builds a Checkout.
func NewCheckout(ctx context.Context, carts cartGetter, total func(int) (int, error), currency string) *Checkout {
	return &Checkout{carts: carts, total: total, currency: currency}
}

// NewStoreFor is not a coordinator constructor.
func NewStoreFor(string) *Store { return &Store{} }
