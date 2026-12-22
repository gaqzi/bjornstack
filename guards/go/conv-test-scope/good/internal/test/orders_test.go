// The tenant rule's cases are unit tests in orders/. These three are the
// black-box path, two happy and one unhappy, an id that climbs out of its
// tenant; each takes its tenant and ids from newScope so a second run on
// the shared store does not collide with the first.

package test_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-scope/good/internal/testsetup"
)

func TestOrders_Create(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	order := testsetup.Order().WithTenant(s.Tenant()).WithID(s.ID("order")).Build()

	require.NoError(t, shop.Create(t.Context(), order), "expected the order to be created")
}

func TestOrders_Count(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	require.NoError(t, shop.Create(t.Context(), testsetup.Order().WithTenant(s.Tenant()).WithID(s.ID("first")).Build()), "expected the first order to be created")
	require.NoError(t, shop.Create(t.Context(), testsetup.Order().WithTenant(s.Tenant()).WithID(s.ID("second")).Build()), "expected the second order to be created")

	got, err := shop.Count(t.Context(), s.Tenant())

	require.NoError(t, err, "expected the orders to be counted")
	require.Equal(t, 2, got, "expected only this test's orders in its tenant")
}

func TestOrders_Refuse(t *testing.T) {
	t.Parallel()
	s := newScope(t)
	escaped := s.ID("escaped")
	climbing := "../" + escaped

	err := shop.Create(t.Context(), testsetup.Order().WithTenant(s.Tenant()).WithID(climbing).Build())

	require.Error(t, err, "expected an id that climbs out of its tenant to be refused")
	got, err := shop.Count(t.Context(), escaped)
	require.NoError(t, err, "expected the tenant of the escaped name to be counted")
	require.Equal(t, 0, got, "expected nothing written outside the tenant")
}
