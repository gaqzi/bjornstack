// Package bad breaks v-agreed-deviation (docs/guards/go-catalog.md,
// "Conventions that unlock guards"; row c-pbp-review).
package bad

import "bytes"

// Status is an order's state.
type Status int

// Breaks c-pbp-review: a deviation with a reason but no agreement.
const (
	Unset Status = iota //nolint:enumstart // zero is the unset state
	Placed
)

// Breaks c-pbp-review: the agreement bead is still open.
var cache = map[string]Status{} //nolint:gochecknoglobals // read-mostly cache (agreed demo-pending)

// Breaks c-pbp-review: the agreement bead does not exist.
var registry = map[string]string{} //nolint:gochecknoglobals // set once in init (agreed demo-nosuch)

// Render writes s; the errcheck nolint is the rule's own allowed case,
// not a deviation, so it needs only a reason.
func Render(s Status) string {
	var b bytes.Buffer
	b.WriteString(registry[cache["x"].String()]) //nolint:errcheck // bytes.Buffer.WriteString never fails
	return b.String()
}

// String names the status.
func (s Status) String() string {
	if s == Placed {
		return "placed"
	}
	return "unset"
}
