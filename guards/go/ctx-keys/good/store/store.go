// Package store takes ctx from its caller, and keeps a deprecated shim
// for callers that do not pass one yet (languages/go.md ctx-sources,
// ctx-retrofit).
package store

import (
	"context"
	"time"
)

// LoadContext loads id, giving up after a second or when ctx ends.
func LoadContext(ctx context.Context, id string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return fetch(ctx, id)
}

// Load loads id.
//
// Deprecated: use LoadContext, which takes the caller's ctx.
func Load(id string) (string, error) {
	return LoadContext(context.Background(), id)
}

func fetch(ctx context.Context, id string) (string, error) {
	return id, ctx.Err()
}
