package test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/orders"
	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/bad/test/a"
)

// Breaks v-test-scope (guards/go/catalog.md, "Conventions that
// unlock guards"; row c-test-isolation-identity): no newScope(t), so
// the order lands in the builder's static tenant, shared by every test.
func TestOrders_Create(t *testing.T) {
	t.Parallel()
	order := a.Order().WithID("order-1").Build()

	require.NoError(t, orders.Shared.Create(order), "expected the order to be created")
}

// Breaks v-test-scope (row c-test-isolation-identity): it calls
// newScope(t) but passes a literal id to WithID, so two runs of the
// suite against one database collide.
func TestOrders_Count(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	require.NoError(t, orders.Shared.Create(a.Order().WithTenant(s.Tenant()).WithID("first").Build()), "expected the first order to be created")

	got := orders.Shared.Count(s.Tenant())

	require.Equal(t, 1, got, "expected only this test's order in its tenant")
}
