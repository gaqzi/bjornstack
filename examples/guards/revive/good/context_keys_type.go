// Rule: revive context-keys-type. Catalog a-ctx-key-type.

package good

import "context"

type userKey struct{}

// WithUser keys the value with an unexported type.
func WithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}
