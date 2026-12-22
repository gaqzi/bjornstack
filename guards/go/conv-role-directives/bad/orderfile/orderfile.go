// Package orderfile reads orders from disk.
//
//bs:edge
package orderfile

import (
	"fmt"
	"os"
)

// Read returns the order file with the id.
func Read(dir, id string) ([]byte, error) {
	// The id is not trusted: a root refuses one that leads out of dir,
	// which joining the paths would follow.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("read order %s: %v", id, err)
	}
	defer func() { _ = root.Close() }()
	b, err := root.ReadFile(id)
	if err != nil {
		// Rule: languages/go.md err-wrap-verb; catalog row c-err-edge-verb.
		// %w at the edge passes the file system's identity on.
		return nil, fmt.Errorf("read order %s: %w", id, err)
	}
	return b, nil
}
