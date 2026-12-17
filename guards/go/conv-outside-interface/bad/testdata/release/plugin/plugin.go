// Package plugin defines what exporters in other modules implement.
// This copy is the last release, the baseline for ifacegrow.
package plugin

import "context"

// Exporter is implemented by exporters in other modules.
//
//bs:implemented-outside
type Exporter interface {
	Export(ctx context.Context, rows [][]string) error
}
