// Rule: embeddedstructfieldcheck forbid-mutex. Catalog a-no-mutex-embed
// (go.md iface-grow:1108).

package good

import "sync"

// Cache keeps its mutex in a named, unexported field.
type Cache struct {
	mu    sync.Mutex
	items map[string]string
}

// Get reads one item under the lock.
func (c *Cache) Get(k string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.items[k]
}
