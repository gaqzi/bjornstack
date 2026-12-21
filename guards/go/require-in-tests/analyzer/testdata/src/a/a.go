package a

// Store saves names.
type Store interface {
	Save(name string) error
}

// Register saves a name through store.
func Register(store Store, name string) error {
	return store.Save(name)
}

// Pool releases what it holds when Cleanup's function runs. It is not
// a testing type.
type Pool struct{}

// Cleanup runs f.
func (*Pool) Cleanup(f func()) { f() }
