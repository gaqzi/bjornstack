// Package eventstore appends events. It is the one package besides the
// projectors that writes to the database.
package eventstore

import (
	"context"
	"database/sql"
	"fmt"
)

// Event is one stored fact.
type Event struct {
	Stream string
	Type   string
	Data   []byte
}

// Store appends events to the events table.
type Store struct{ db *sql.DB }

// New returns a Store over db.
func New(db *sql.DB) *Store { return &Store{db: db} }

// Append stores e.
func (s *Store) Append(ctx context.Context, e Event) error {
	if _, err := s.db.ExecContext(ctx, `INSERT INTO events (stream, type, data) VALUES ($1, $2, $3)`, e.Stream, e.Type, e.Data); err != nil {
		return fmt.Errorf("append %s to %s: %w", e.Type, e.Stream, err)
	}
	return nil
}
