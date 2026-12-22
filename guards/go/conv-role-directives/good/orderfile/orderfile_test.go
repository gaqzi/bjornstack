package orderfile_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/orderfile"
)

func TestRepository_SKUs(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	dir := filepath.Join(parent, "orders")
	require.NoError(t, os.Mkdir(dir, 0o700), "expected to make the orders directory")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "o1"), nil, 0o600), "expected to write an empty order")
	require.NoError(t, os.WriteFile(filepath.Join(parent, "outside"), []byte("sku-1"), 0o600), "expected to write a file outside the directory")

	tests := []struct {
		name   string
		id     string
		assert func(t *testing.T, got []string, err error)
	}{
		{
			name: "an empty file is an empty order",
			id:   "o1",
			assert: func(t *testing.T, _ []string, err error) {
				t.Helper()
				require.ErrorIs(t, err, order.ErrEmpty, "expected an empty file to be an empty order")
			},
		},
		{
			name: "an id that climbs out of the directory is refused",
			id:   "../outside",
			assert: func(t *testing.T, _ []string, err error) {
				t.Helper()
				require.Error(t, err, "expected the file outside the directory to be refused")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := orderfile.Repository{Dir: dir}.SKUs(tt.id)

			tt.assert(t, got, err)
		})
	}
}
