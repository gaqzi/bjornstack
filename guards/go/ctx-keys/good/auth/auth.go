// Package auth puts the principal in ctx under an unexported key type,
// with exported functions to set and get it (languages/go.md ctx-scope).
package auth

import "context"

type principalKey struct{}

// WithPrincipal returns a ctx that carries user as the principal.
func WithPrincipal(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, principalKey{}, user)
}

// Principal returns the principal ctx carries, and whether it has one.
func Principal(ctx context.Context) (string, bool) {
	user, ok := ctx.Value(principalKey{}).(string)
	return user, ok
}
