package a

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	"pb"
)

func TestOrder_Compare(t *testing.T) {
	want, got := &pb.Order{ID: "a"}, &pb.Order{ID: "a"}

	require.Equal(t, want, got)                                               // want `require.Equal compares protobuf messages`
	require.NotEqual(t, want, got)                                            // want `require.NotEqual compares protobuf messages`
	assert.EqualValues(t, []*pb.Order{want}, []*pb.Order{got})                // want `assert.EqualValues compares protobuf messages`
	require.Equal(t, map[string]*pb.Order{"a": want}, map[string]*pb.Order{}) // want `require.Equal compares protobuf messages`
	require.New(t).Equal(want, got)                                           // want `require.Equal compares protobuf messages`
	require.Len(t, []*pb.Order{want}, 1)
	require.Equal(t, pb.Plain{ID: "a"}, pb.Plain{ID: "a"})
	require.Equal(t, want.ID, got.ID)

	_ = cmp.Diff(want, got, protocmp.Transform())
	_ = cmp.Equal(want, got, cmp.Option(nil), protocmp.Transform())
	_ = cmp.Diff(want, got)                   // want `cmp.Diff without protocmp.Transform\(\)`
	_ = cmp.Equal(want, got, cmp.Option(nil)) // want `cmp.Equal without protocmp.Transform\(\)`
	_ = cmp.Diff(pb.Plain{}, pb.Plain{})      // want `cmp.Diff without protocmp.Transform\(\)`

	opts := []cmp.Option{protocmp.Transform()}
	_ = cmp.Diff(want, got, opts...)
}
