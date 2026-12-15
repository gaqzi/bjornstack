// Package store declares the fixture's interfaces.
package store

// Store has two implementations, mem and disk, and a double; it has a
// suite, which disk's tests skip.
type Store interface{ Get(id int) (string, error) }

// Clock has one implementation and needs no suite.
type Clock interface{ Now() int }

// Lonely has one implementation and a test/a double, and no suite.
type Lonely interface{ Ping() }

// Empty has no methods; everything implements it.
type Empty interface{}

type hidden interface{ Get(id int) (string, error) }
