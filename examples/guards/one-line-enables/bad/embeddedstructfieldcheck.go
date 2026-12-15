// Rule: embeddedstructfieldcheck forbid-mutex. Catalog a-no-mutex-embed
// (go.md iface-grow:1108): never embed a sync.Mutex.

package bad

import "sync"

// Cache embeds the mutex, so Lock and Unlock become part of its API.
type Cache struct {
	sync.Mutex

	items map[string]string
}
