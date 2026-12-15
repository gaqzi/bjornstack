// Package plugin defines what exporters in other modules implement.
package plugin

import "context"

// Exporter is implemented by exporters in other modules.
//
// Rule: languages/go.md iface-grow; catalog row c-iface-grow. Flush is
// new since the release in testdata/release, so every outside
// implementer stops compiling.
//
//bs:implemented-outside
type Exporter interface {
	Export(ctx context.Context, rows [][]string) error
	Flush(ctx context.Context) error
}
