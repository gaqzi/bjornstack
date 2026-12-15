// Package good holds a store whose test keeps languages/go.md
// testify-traps and t-context-cleanup (catalog rows
// b-parent-t-in-subtest and b-t-context-in-cleanup,
// docs/guards/go-catalog.md).
package good

import (
	"context"
	"sync"
)

// Store holds names in memory.
type Store struct {
	mu    sync.Mutex
	names map[string]bool
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{names: map[string]bool{}}
}

// Add stores name. It fails if ctx is done.
func (s *Store) Add(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.names[name] = true
	return nil
}

// Remove deletes name. It fails if ctx is done.
func (s *Store) Remove(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.names, name)
	return nil
}
