package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/internal/testsetup"
)

// Breaks v-test-scope (guards/go/catalog.md, "Conventions that
// unlock guards"; row c-test-isolation-identity): no newScope(t), so
// the order lands in the builder's static tenant, shared by every test.
func TestOrders_Create(t *testing.T) {
	t.Parallel()
	order := testsetup.Order().WithID("order-1").Build()

	require.NoError(t, shop.Create(t.Context(), order), "expected the order to be created")
}

// Breaks v-test-scope (row c-test-isolation-identity): it calls
// newScope(t) but passes a literal id to WithID, so two runs of the
// suite against one database collide.
func TestOrders_Count(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	require.NoError(t, shop.Create(t.Context(), testsetup.Order().WithTenant(s.Tenant()).WithID("first").Build()), "expected the first order to be created")

	got, err := shop.Count(t.Context(), s.Tenant())

	require.NoError(t, err, "expected the orders to be counted")
	require.Equal(t, 1, got, "expected only this test's order in its tenant")
}

// Breaks v-test-scope (row c-test-isolation-identity): no newScope(t),
// so its tenant and id are the same on every run; it stays repeatable
// only because a refused create stores no order.
func TestOrders_Refuse(t *testing.T) {
	t.Parallel()
	escaped := "escaped-order"
	climbing := "../" + escaped

	err := shop.Create(t.Context(), testsetup.Order().WithTenant("tenant-0b5c").WithID(climbing).Build())

	require.Error(t, err, "expected an id that climbs out of its tenant to be refused")
	got, err := shop.Count(t.Context(), escaped)
	require.NoError(t, err, "expected the tenant of the escaped name to be counted")
	require.Equal(t, 0, got, "expected nothing written outside the tenant")
}
