// Rule: sloglint static-msg. Catalog a-slog-static-msg (go.md
// log-style:1347).

package good

import (
	"context"
	"log/slog"
)

// Login logs a fixed message with the user as an attribute.
func Login(ctx context.Context, log *slog.Logger, user string) {
	log.InfoContext(ctx, "user logged in", slog.String("user", user))
}
