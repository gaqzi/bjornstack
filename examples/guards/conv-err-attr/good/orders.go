// Package good saves orders and handles each failure once.
package good

import (
	"context"
	"fmt"
	"log/slog"
)

// Store saves an order.
type Store interface {
	Save(ctx context.Context, id string) error
}

// Place saves the order and returns the store's failure, wrapped; the
// caller decides whether to log it.
func Place(ctx context.Context, s Store, id string) error {
	if err := s.Save(ctx, id); err != nil {
		return fmt.Errorf("place order %s: %w", id, err)
	}
	return nil
}

// Handle places the order and handles its failure by logging it,
// returning nothing.
func Handle(ctx context.Context, log *slog.Logger, s Store, id string) {
	if err := Place(ctx, s, id); err != nil {
		log.ErrorContext(ctx, "place order", "order_id", id, "err", err)
	}
}
