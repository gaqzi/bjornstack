// Package mem keeps items in memory.
package mem

// Store implements store.Store.
type Store struct{}

// Get returns the item.
func (Store) Get(id int) (string, error) { return "", nil }

// Ticker implements store.Clock and store.Lonely.
type Ticker struct{}

// Now returns 0.
func (Ticker) Now() int { return 0 }

// Ping pings.
func (*Ticker) Ping() {}
