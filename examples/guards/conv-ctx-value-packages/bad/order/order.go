// Breaks c-ctx-scope-data (docs/guards/go-catalog.md, v-ctx-value-packages):
// order is not a listed package, and it carries business data in ctx.
// Source: go.md ctx-scope.

package order

import "context"

type customerKey struct{}

// WithCustomer stashes the customer id for code further down.
func WithCustomer(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, customerKey{}, id)
}

// Customer reads the id back.
func Customer(ctx context.Context) string {
	id, _ := ctx.Value(customerKey{}).(string)
	return id
}
