// Package signup registers users. Breaks v-event-store-writer
// (docs/guards/go-catalog.md, "Conventions that unlock guards"; row
// c-replay, violation state-only-from-projectors): the handler inserts
// the user row itself, in the transaction that stores the event, so a
// rebuild from events runs different code from the live path.
package signup

import (
	"context"
	"database/sql"
	"fmt"
)

// Handler signs users up.
type Handler struct{ db *sql.DB }

// New returns a Handler over db.
func New(db *sql.DB) *Handler { return &Handler{db: db} }

// SignUp stores "user created" and writes the users row.
func (h *Handler) SignUp(ctx context.Context, email string) (err error) {
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sign up %s: %w", email, err)
	}
	defer func() {
		if err != nil {
			err = fmt.Errorf("sign up %s: %w", email, err)
			_ = tx.Rollback() // the first error is the one to report
		}
	}()
	if _, err = tx.ExecContext(ctx, `INSERT INTO events (stream, type, data) VALUES ($1, 'user-created', $2)`, "user-"+email, email); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO users (email) VALUES ($1)`, email); err != nil {
		return err
	}
	return tx.Commit()
}
