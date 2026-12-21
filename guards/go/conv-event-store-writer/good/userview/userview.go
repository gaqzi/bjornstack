// Package userview projects user events into the users table.
//
//bs:projector
package userview

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-event-store-writer/good/eventstore"
)

// Projector writes the users table from events.
type Projector struct{ db *sql.DB }

// New returns a Projector over db.
func New(db *sql.DB) *Projector { return &Projector{db: db} }

// Apply writes the state e implies.
func (p *Projector) Apply(ctx context.Context, e eventstore.Event) error {
	if e.Type != "user-created" {
		return nil
	}
	if _, err := p.db.ExecContext(ctx, `INSERT INTO users (email) VALUES ($1)`, string(e.Data)); err != nil {
		return fmt.Errorf("project %s: %w", e.Type, err)
	}
	return nil
}
