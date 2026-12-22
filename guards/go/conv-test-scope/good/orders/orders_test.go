package orders_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/orders"
)

func TestStore_Create(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		tenant string
		quoted string
	}{
		{name: "a tenant of two path elements is refused", tenant: "acme/nested", quoted: `"acme/nested"`},
		{name: "a tenant naming the parent directory is refused", tenant: "..", quoted: `".."`},
		{name: "a tenant naming the current directory is refused", tenant: ".", quoted: `"."`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			store := orders.Store{Dir: t.TempDir()}

			err := store.Create(orders.Order{Tenant: tt.tenant, ID: "order-1", Cents: 100})

			require.ErrorContains(t, err, tt.quoted, "expected create to refuse the tenant")
		})
	}
}

func TestStore_Count(t *testing.T) {
	t.Parallel()
	store := orders.Store{Dir: t.TempDir()}

	_, err := store.Count("acme/nested")

	require.ErrorContains(t, err, `"acme/nested"`, "expected count to refuse the tenant")
}
