// Rule: languages/go.md test-protobuf, catalog b-proto-compare.
// require.Equal compares protobuf messages field by field, internal
// state included: proto.Size in Stamp fills the message's size cache
// and type info, so two equal timestamps compare unequal and this test
// fails on a correct Stamp with a 1500-line diff. cmp.Diff without
// protocmp.Transform panics.
package bad_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/gaqzi/bjornstack/guards/go/proto-compare/bad"
)

func TestStamp(t *testing.T) {
	at := time.Date(2026, 3, 14, 15, 9, 26, 0, time.UTC)

	got, _ := bad.Stamp(at)

	require.Equal(t, &timestamppb.Timestamp{Seconds: at.Unix()}, got, "expected the stamp to carry the time")
}

func TestStamp_Diff(t *testing.T) {
	at := time.Date(2026, 3, 14, 15, 9, 26, 0, time.UTC)

	got, _ := bad.Stamp(at)

	if diff := cmp.Diff(&timestamppb.Timestamp{Seconds: at.Unix()}, got); diff != "" {
		t.Errorf("Stamp mismatch (-want +got):\n%s", diff)
	}
}
