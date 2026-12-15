// Package flags holds every rollout flag and is the only way to read
// one (v-flag-registry, docs/guards/go-catalog.md).
package flags

import "context"

// Flag names a rollout flag.
type Flag string

type ctxKey struct{}

// With returns ctx with the given flags on; every other flag is off.
func With(ctx context.Context, on ...Flag) context.Context {
	set := map[Flag]bool{}
	for _, f := range on {
		set[f] = true
	}
	return context.WithValue(ctx, ctxKey{}, set)
}

// On reports whether f is on in ctx.
func On(ctx context.Context, f Flag) bool {
	set, _ := ctx.Value(ctxKey{}).(map[Flag]bool)
	return set[f]
}
