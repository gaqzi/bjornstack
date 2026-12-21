// Package good follows v-agreed-deviation: its one deviation names an
// agreement that .bjornstack/conventions.md records.
package good

import "bytes"

// Status is an order's state.
type Status int

// The states an order moves through.
const (
	Unset Status = iota //nolint:enumstart // zero is the unset state (agreed enum-zero-unset)
	Placed
)

// Render writes s. errcheck already leaves bytes.Buffer writes alone,
// so the call needs no nolint.
func Render(s Status) string {
	var b bytes.Buffer
	b.WriteString(s.String())
	return b.String()
}

// String names the status.
func (s Status) String() string {
	if s == Placed {
		return "placed"
	}
	return "unset"
}
