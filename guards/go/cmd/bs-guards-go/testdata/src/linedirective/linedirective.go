// Package linedirective is positioned in another file by a line
// directive, as the files cgo rewrites are.
package linedirective

type Status int

//line original.go:20
const (
	Unset Status = iota //nolint:enumstart // zero is the unset state
	Placed
)
