// The example has no unit tests; these two cases are the black-box
// path, each taking its tenant and ids from newScope so a second run on
// the shared store does not collide with the first.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/orders"
	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/test/a"
)

func TestOrders_Create(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	order := a.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()

	require.NoError(t, orders.Shared.Create(order), "expected the order to be created")
}

func TestOrders_Count(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	require.NoError(t, orders.Shared.Create(a.Order().WithTenant(s.Tenant()).WithID(s.ID("first")).Build()), "expected the first order to be created")
	require.NoError(t, orders.Shared.Create(a.Order().WithTenant(s.Tenant()).WithID(s.ID("second")).Build()), "expected the second order to be created")

	got := orders.Shared.Count(s.Tenant())

	require.Equal(t, 2, got, "expected only this test's orders in its tenant")
}
