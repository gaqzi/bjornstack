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

// A case name may repeat a word of the sentence, as "lines" here.
func TestCart_Total_of_equal_lines(t *testing.T) {
	tests := []struct {
		name string
		cart good.Cart
		want int
	}{
		{name: "two lines of 100 sum to 200", cart: good.Cart{Lines: []int{100, 100}}, want: 200},
		{name: "three lines of 100 sum to 300", cart: good.Cart{Lines: []int{100, 100, 100}}, want: 300},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.cart.Total()

			require.Equal(t, tc.want, got, "expected the sum of the equal lines")
		})
	}
}
