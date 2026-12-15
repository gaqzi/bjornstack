// Rule: go vet clean (copylocks analyzer). Catalog a-baseline (go.md
// tool-finish:61).

package good

import "sync"

// Counter guards n with a mutex.
type Counter struct {
	mu sync.Mutex
	n  int
}

// Value takes a pointer receiver, so the mutex is shared, not copied.
func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
