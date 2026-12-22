// Package edgefile is an edge to the file system, which calls no network
// service. web imports net/http; edgefile does not.
//
//bs:edge
package edgefile

import (
	"os"

	"web"
)

var _ web.Handler

type reader interface {
	Read(name string) ([]byte, error)
}

// Store reads files.
type Store struct{ r reader }

// Read reads a file.
func Read(name string) ([]byte, error) { return os.ReadFile(name) }
