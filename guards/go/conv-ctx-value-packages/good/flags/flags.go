// Package flags owns the rollout flags ctx value; it is on the list in
// .golangci.yml, so its context.WithValue passes (v-ctx-value-packages).
package flags

import "context"

// Flag names a rollout flag.
type Flag string

type key struct{}

// With returns a ctx with the given flags on; every other flag is off.
func With(ctx context.Context, on ...Flag) context.Context {
	set := map[Flag]bool{}
	for _, f := range on {
		set[f] = true
	}
	return context.WithValue(ctx, key{}, set)
}

// On reports whether f is on in ctx.
func On(ctx context.Context, f Flag) bool {
	set, _ := ctx.Value(key{}).(map[Flag]bool)
	return set[f]
}
