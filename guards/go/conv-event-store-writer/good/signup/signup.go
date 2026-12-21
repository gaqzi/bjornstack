// Package signup registers users by storing an event; the users table
// is the projector's.
package signup

import (
	"context"
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-event-store-writer/good/eventstore"
)

// Handler signs users up.
type Handler struct{ store *eventstore.Store }

// New returns a Handler storing to store.
func New(store *eventstore.Store) *Handler { return &Handler{store: store} }

// SignUp stores "user created" for email.
func (h *Handler) SignUp(ctx context.Context, email string) error {
	if err := h.store.Append(ctx, eventstore.Event{Stream: "user-" + email, Type: "user-created", Data: []byte(email)}); err != nil {
		return fmt.Errorf("sign up %s: %w", email, err)
	}
	return nil
}
