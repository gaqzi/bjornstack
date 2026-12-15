// Rule: revive context-keys-type. Catalog a-ctx-key-type (go.md
// ctx-scope:246): a ctx value's key is not a built-in type.

package bad

import "context"

// WithUser keys the value with a plain string.
func WithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, "user", user)
}
