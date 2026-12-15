// Package good follows v-agreed-deviation: its one deviation names a
// closed bead.
package good

import "bytes"

// Status is an order's state.
type Status int

const (
	Unset Status = iota //nolint:enumstart // zero is the unset state (agreed demo-agreed)
	Placed
)

// Render writes s; the errcheck nolint is the rule's own allowed case,
// not a deviation, so it needs only a reason.
func Render(s Status) string {
	var b bytes.Buffer
	b.WriteString(s.String()) //nolint:errcheck // bytes.Buffer.WriteString never fails
	return b.String()
}

// String names the status.
func (s Status) String() string {
	if s == Placed {
		return "placed"
	}
	return "unset"
}
