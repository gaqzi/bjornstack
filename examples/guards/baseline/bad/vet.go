// Rule: go vet clean (copylocks analyzer). Catalog a-baseline (go.md
// tool-finish:61).

package bad

import "sync"

// Counter guards n with a mutex.
type Counter struct {
	mu sync.Mutex
	n  int
}

// Value takes the receiver by value, copying the mutex.
func (c Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
