// Package plain is not test/a, so its Build methods are not builders.
package plain

// Thing builds nothing the analyzers care about.
type Thing struct{}

// Build returns a value.
func (Thing) Build() Thing { return Thing{} }
