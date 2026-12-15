// Package plugin defines what exporters in other modules implement.
package plugin

import "context"

// Exporter is implemented by exporters in other modules.
//
//bs:implemented-outside
type Exporter interface {
	Export(ctx context.Context, rows [][]string) error
}

// Flusher is an Exporter that buffers. It grows Exporter alongside
// instead of changing it; callers check for it with a type assertion.
//
//bs:implemented-outside
type Flusher interface {
	Exporter
	Flush(ctx context.Context) error
}
