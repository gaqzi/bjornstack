package a

// Store saves names.
type Store interface {
	Save(name string) error
}

// Register saves a name through store.
func Register(store Store, name string) error {
	return store.Save(name)
}
