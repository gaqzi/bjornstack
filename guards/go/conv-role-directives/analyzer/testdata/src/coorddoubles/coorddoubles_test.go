package coorddoubles_test

import (
	"context"
	"testing"

	"coorddoubles"
	shared "coorddoubles/internal/testsetup/a"
	legacy "coorddoubles/legacy/test/a"
	rootlegacy "test/a"
	rootshared "testsetup/a"
)

type fakeCarts struct{}

func (fakeCarts) Cart(context.Context, string) (int, error) { return 0, nil }

func TestCheckout_Run(t *testing.T) {
	total := func(int) (int, error) { return 0, nil }

	_ = coorddoubles.NewCheckout(t.Context(), fakeCarts{}, total, "EUR")
	_ = coorddoubles.NewCheckout(t.Context(), &fakeCarts{}, func(int) (int, error) { return 1, nil }, "EUR")
	_ = coorddoubles.NewCheckout(context.Background(), coorddoubles.DBCarts{}, total, "EUR") // want `argument to coordinator constructor NewCheckout is not a double` `argument to coordinator constructor NewCheckout is not a double`
	_ = coorddoubles.NewCheckout(t.Context(), nil, total, "EUR")                             // want `is not a double`
	_ = coorddoubles.NewStoreFor("x")
}

func TestCheckout_SharedDoubles(t *testing.T) {
	total := func(int) (int, error) { return 0, nil }

	_ = coorddoubles.NewCheckout(t.Context(), shared.Carts{}, total, "EUR")
	_ = coorddoubles.NewCheckout(t.Context(), rootshared.Carts{}, total, "EUR")
	_ = coorddoubles.NewCheckout(t.Context(), legacy.Carts{}, total, "EUR")     // want `is not a double`
	_ = coorddoubles.NewCheckout(t.Context(), rootlegacy.Carts{}, total, "EUR") // want `is not a double`
}
