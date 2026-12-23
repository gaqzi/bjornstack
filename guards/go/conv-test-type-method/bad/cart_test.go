package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-type-method/bad"
)

// Flagged: test-case-names ("A case name leaves out the type and
// method, the function or the feature that the outer test's name
// starts with."), catalog row c-test-case-names (convention
// v-test-type-method). The first name repeats the type and the method
// (the report names the first), the second the type, the third the method.
func TestCart_Total(t *testing.T) {
	tests := []struct {
		name string
		cart bad.Cart
		want int
	}{
		{name: "total of an empty cart is zero", cart: bad.Cart{}, want: 0},
		{name: "a cart with two lines sums both", cart: bad.Cart{Lines: []int{100, 250}}, want: 350},
		{name: "Total_counts_a_single_line", cart: bad.Cart{Lines: []int{100}}, want: 100},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.cart.Total()

			require.Equal(t, tc.want, got, "expected the sum of the lines")
		})
	}
}
