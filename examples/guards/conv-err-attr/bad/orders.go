// Package bad saves orders and logs the failure twice.
package bad

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

// Store saves an order.
type Store interface {
	Save(ctx context.Context, id string) error
}

// Place saves the order and returns the store's failure, wrapped.
//
// Flagged: log-style ("a unit that returns it does not also log it"),
// catalog row c-log-once (convention v-err-attr). The caller logs the
// returned error again, so one failure shows up twice.
func Place(ctx context.Context, log *slog.Logger, s Store, id string) error {
	if err := s.Save(ctx, id); err != nil {
		log.ErrorContext(ctx, "save order", "order_id", id, "err", err)
		return fmt.Errorf("place order %s: %w", id, err)
	}
	return nil
}

// Cancel returns the store's failure as it is.
//
// Flagged: log-style, catalog row c-log-once.
func Cancel(ctx context.Context, s Store, id string) error {
	err := s.Save(ctx, id)
	if errors.Is(err, context.Canceled) {
		return nil
	}
	slog.Warn("cancel order", slog.String("order_id", id), slog.Any("err", err))
	return err
}
