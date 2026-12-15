// Follows languages/go.md test-protobuf, catalog b-proto-compare: the
// message is compared with cmp.Diff and protocmp.Transform(), which
// compares the fields protobuf defines and ignores its internal state,
// and the message labels the sides.
package good_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/timestamppb"

	"example.com/guards/proto-compare/good"
)

func TestStamp(t *testing.T) {
	at := time.Date(2026, 3, 14, 15, 9, 26, 0, time.UTC)

	got, _ := good.Stamp(at)

	if diff := cmp.Diff(&timestamppb.Timestamp{Seconds: at.Unix()}, got, protocmp.Transform()); diff != "" {
		t.Errorf("Stamp mismatch (-want +got):\n%s", diff)
	}
}
