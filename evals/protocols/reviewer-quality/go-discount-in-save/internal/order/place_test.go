package order_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"example.com/shop/internal/order"
)

func TestPlace_SavesTheOrderWithItsDiscount(t *testing.T) {
	tests := []struct {
		name          string
		member        bool
		totalCents    int
		discountCents int
	}{
		{name: "a member's large order gets 15 percent", member: true, totalCents: 100_000, discountCents: 15_000},
		{name: "a member's order just below large gets 5 percent", member: true, totalCents: 99_980, discountCents: 4_999},
		{name: "anyone else's large order gets 10 percent", member: false, totalCents: 100_000, discountCents: 10_000},
		{name: "anyone else's order just below large gets nothing", member: false, totalCents: 99_999, discountCents: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			placed := order.Order{ID: "o-1", Member: tt.member, TotalCents: tt.totalCents}
			want := order.Order{ID: "o-1", Member: tt.member, TotalCents: tt.totalCents, DiscountCents: tt.discountCents}
			save := func(_ context.Context, o order.Order) error {
				if o != want {
					t.Errorf("saved %+v, want %+v", o, want)
				}
				return nil
			}

			got, err := order.Place(t.Context(), save, placed)

			if err != nil {
				t.Fatalf("Place: %v", err)
			}
			if got != want {
				t.Errorf("Place = %+v, want %+v", got, want)
			}
		})
	}
}

func TestPlace_ReturnsTheSaveFailure(t *testing.T) {
	errFull := errors.New("disk full")
	placed := order.Order{ID: "o-1", TotalCents: 500}
	save := func(_ context.Context, o order.Order) error {
		if o != placed {
			t.Errorf("saved %+v, want %+v", o, placed)
		}
		return errFull
	}

	_, err := order.Place(t.Context(), save, placed)

	if !errors.Is(err, errFull) || !strings.Contains(err.Error(), "o-1") {
		t.Errorf("Place error = %v, want %v naming o-1", err, errFull)
	}
}
