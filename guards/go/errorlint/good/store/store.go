// Package store reads settings from disk. It is the edge to the file
// system.
//
//bs:edge
package store

import (
	"fmt"
	"os"
)

// AtEdge formats with %v on purpose (go.md err-wrap-verb); errorf: false
// leaves it alone.
func AtEdge(path string) error {
	if _, err := os.ReadFile(path); err != nil {
		return fmt.Errorf("load: %v", err)
	}
	return nil
}
