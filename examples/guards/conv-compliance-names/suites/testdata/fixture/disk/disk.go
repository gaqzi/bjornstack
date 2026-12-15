// Package disk keeps items on disk.
package disk

// Store implements store.Store through its pointer.
type Store struct{ dir string }

// Get returns the item.
func (s *Store) Get(id int) (string, error) { return s.dir, nil }
