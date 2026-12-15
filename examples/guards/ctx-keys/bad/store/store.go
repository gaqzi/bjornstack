// Package store makes its own ctx where it should take the caller's:
// b-ctx-background (docs/guards/go-catalog.md; languages/go.md
// ctx-sources).
package store

import (
	"context"
	"time"
)

var rootCtx = context.Background()

// Load starts from context.Background() although it has a ctx to hand.
func Load(ctx context.Context, id string) (string, error) {
	ctx2, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return fetch(ctx2, id)
}

// Save has no ctx parameter and makes one up.
func Save(id string) error {
	_, err := fetch(rootCtx, id)
	return err
}

func fetch(ctx context.Context, id string) (string, error) {
	return id, ctx.Err()
}
