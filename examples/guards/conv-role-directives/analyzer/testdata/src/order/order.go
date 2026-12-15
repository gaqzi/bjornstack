// want package:"role\\(domain\\)"

// Package order is a domain.
//
//bs:domain
package order

// Order is an order.
type Order struct {
	ID    string
	Lines []int
}

// Store keeps orders.
type Store struct{}

// NewStore returns a store.
func NewStore() *Store { return &Store{} }

// Save saves.
func (*Store) Save(Order) error { return nil }
