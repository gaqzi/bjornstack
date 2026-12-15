// Package keys holds ctx key types shared across packages, which
// b-ctx-key-unexported flags where they are used
// (docs/guards/go-catalog.md; languages/go.md ctx-scope).
package keys

// Principal is a shared ctx key type.
type Principal struct{}
