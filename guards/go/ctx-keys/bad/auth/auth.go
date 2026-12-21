// Package auth puts the principal in ctx with keys the analyzer flags.
package auth

import (
	"context"

	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/bad/keys"
)

// PrincipalKey is an exported key type: b-ctx-key-unexported
// (guards/go/catalog.md; languages/go.md ctx-scope).
type PrincipalKey struct{}

// WithPrincipal stores the principal under an exported key type.
func WithPrincipal(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, PrincipalKey{}, user)
}

// WithSharedPrincipal stores it under a key type from another package:
// b-ctx-key-unexported.
func WithSharedPrincipal(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, keys.Principal{}, user)
}
