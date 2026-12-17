// Rule: revive context-as-argument. Catalog a-ctx-first (go.md
// ctx-per-call:229): ctx is the first parameter.

package bad

import "context"

// Fetch takes ctx second.
func Fetch(id string, ctx context.Context) error {
	return ctx.Err()
}
