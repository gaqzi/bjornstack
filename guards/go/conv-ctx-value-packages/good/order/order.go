// Package order passes the customer id as an argument and reaches ctx
// only through logctx (v-ctx-value-packages).
package order

import (
	"context"
	"log/slog"

	"github.com/gaqzi/bjornstack/guards/go/conv-ctx-value-packages/good/logctx"
)

// Place places an order for the customer.
func Place(ctx context.Context, customerID string, items []string) error {
	ctx = logctx.With(ctx, logctx.From(ctx).With(slog.String("customer", customerID)))
	logctx.From(ctx).InfoContext(ctx, "placing order", slog.Int("items", len(items)))
	return ctx.Err()
}
