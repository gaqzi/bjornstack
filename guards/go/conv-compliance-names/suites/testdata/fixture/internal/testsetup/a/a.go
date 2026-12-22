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

// Older is a double of store.Older.
type Older struct{}

// Age ages.
func (Older) Age() {}

// OneStub is a double of store.Stubbed.
type OneStub struct{}

// Stub stubs.
func (OneStub) Stub() {}

// TwoStub is another.
type TwoStub struct{}

// Stub stubs.
func (TwoStub) Stub() {}
