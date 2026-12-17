// Rule: sloglint static-msg. Catalog a-slog-static-msg (go.md
// log-style:1347): a log message is a fixed string; values go in
// attributes.

package bad

import (
	"context"
	"fmt"
	"log/slog"
)

// Login builds the message from a value.
func Login(ctx context.Context, log *slog.Logger, user string) {
	log.InfoContext(ctx, fmt.Sprintf("user %s logged in", user))
}
