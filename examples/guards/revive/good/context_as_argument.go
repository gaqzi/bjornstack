// Rule: revive context-as-argument. Catalog a-ctx-first.

package good

import "context"

// Fetch takes ctx first.
func Fetch(ctx context.Context, id string) error {
	return ctx.Err()
}
