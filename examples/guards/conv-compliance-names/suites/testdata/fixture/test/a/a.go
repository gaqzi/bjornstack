// Package a holds the fixture's doubles.
package a

// Store is a double of store.Store.
type Store struct{}

// Get returns nothing.
func (Store) Get(id int) (string, error) { return "", nil }

// Lonely is a double of store.Lonely.
type Lonely struct{}

// Ping pings.
func (Lonely) Ping() {}
