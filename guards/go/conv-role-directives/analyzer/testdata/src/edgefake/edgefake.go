// Package edgefake is an edge whose tests imitate its client.
//
//bs:edge
package edgefake

import (
	"context"
	"database/sql"
)

type client interface {
	Get(ctx context.Context, key string) (string, error)
}

// Store wraps the client.
type Store struct {
	c  client
	db *sql.DB
}
