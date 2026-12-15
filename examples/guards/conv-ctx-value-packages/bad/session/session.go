// Breaks c-ctx-scope-data (docs/guards/go-catalog.md, v-ctx-value-packages):
// an aliased import of context does not hide the call, since forbidigo
// matches the resolved package (analyze-types).
// Source: go.md ctx-scope.

package session

import stdctx "context"

type cartKey struct{}

// WithCart carries the cart in ctx instead of passing it.
func WithCart(ctx stdctx.Context, cart []string) stdctx.Context {
	return stdctx.WithValue(ctx, cartKey{}, cart)
}
