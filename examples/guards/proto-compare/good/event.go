// Package good stamps events with a protobuf timestamp; its test follows
// languages/go.md test-protobuf (catalog row b-proto-compare,
// docs/guards/go-catalog.md).
package good

import (
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Stamp returns the wire form of t and the size it will take on the
// wire, as a sender sizing its buffer would.
func Stamp(t time.Time) (*timestamppb.Timestamp, int) {
	ts := timestamppb.New(t)
	return ts, proto.Size(ts)
}
