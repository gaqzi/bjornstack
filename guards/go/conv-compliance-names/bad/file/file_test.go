package file_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/file"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order"
)

// Flagged: compliance-suite ("Each implementation wires its factory in
// a thin test"), catalog row c-compliance-suite (convention
// v-compliance-names). This test checks one case by hand instead of
// running ordertest.RepositoryTest, so file.Repository is never held
// to the contract memory.Repository passes.
func TestRepository_Get(t *testing.T) {
	r := file.Repository{Dir: t.TempDir()}
	require.NoError(t, r.Save(order.Order{ID: "o1", Total: 250}))

	got, err := r.Get("o1")

	require.NoError(t, err)
	require.Equal(t, order.Order{ID: "o1", Total: 250}, got, "expected the saved order")
}
