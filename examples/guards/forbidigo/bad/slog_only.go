// Breaks a-slog-only: logging with fmt, log or the global slog logger (forbidigo).
// Catalog row a-slog-only (docs/guards/go-catalog.md), source go.md log-style, ctx-scope.

package bad

import (
	"fmt"
	"log"
	"log/slog"
)

// Report logs how many items were processed.
func Report(n int) {
	fmt.Println("processed", n)
	log.Printf("processed %d", n)
	slog.Default().Info("processed", "count", n)
}
