// Package orders stores orders per tenant. Its Store stands in for the
// shared infrastructure a black-box suite runs against.
package orders

import (
	"errors"
	"sync"
)

// ErrExists is returned when an order id is taken in the tenant.
var ErrExists = errors.New("order exists")

// Order is one order.
type Order struct {
	Tenant string
	ID     string
	Cents  int64
}

// Store holds orders for every tenant. It is safe for concurrent use.
type Store struct {
	mu     sync.Mutex
	orders map[[2]string]Order
}

// Shared is the one store every test talks to, as a shared database
// would be.
var Shared = &Store{orders: map[[2]string]Order{}}

// Create stores o, or returns ErrExists when its id is taken.
func (s *Store) Create(o Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := [2]string{o.Tenant, o.ID}
	if _, ok := s.orders[key]; ok {
		return ErrExists
	}
	s.orders[key] = o
	return nil
}

// Count returns the number of orders in tenant.
func (s *Store) Count(tenant string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for k := range s.orders {
		if k[0] == tenant {
			n++
		}
	}
	return n
}
