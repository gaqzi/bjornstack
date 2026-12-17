// Package logctx owns the logger ctx value; it is on the list in
// .golangci.yml, so its context.WithValue passes (v-ctx-value-packages).
package logctx

import (
	"context"
	"log/slog"
)

type loggerKey struct{}

// With returns a ctx that carries l.
func With(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, l)
}

// From returns the logger in ctx, or a discarding one.
func From(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.New(slog.DiscardHandler)
}
