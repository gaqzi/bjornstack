// Passes a-slog-only: log through the logger the caller hands over (forbidigo).
// Catalog row a-slog-only (docs/guards/go-catalog.md), source go.md log-style, ctx-scope.

package good

import "log/slog"

// Report logs how many items were processed.
func Report(logger *slog.Logger, n int) {
	logger.Info("processed", "count", n)
}
