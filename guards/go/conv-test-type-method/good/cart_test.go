package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-type-method/good"
)

func TestCart_Total(t *testing.T) {
	tests := []struct {
		name string
		cart good.Cart
		want int
	}{
		{name: "no lines sum to zero", cart: good.Cart{}, want: 0},
		{name: "two lines sum to both prices", cart: good.Cart{Lines: []int{100, 250}}, want: 350},
		{name: "one line sums to its price", cart: good.Cart{Lines: []int{100}}, want: 100},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.cart.Total()

			require.Equal(t, tc.want, got, "expected the sum of the lines")
		})
	}
}
