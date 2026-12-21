// Follows languages/go.md test-names, catalog b-test-names: the outer
// test is Test<Type>_<Method> and each case name is a sentence with no
// '/', so `go test -run 'TestCart_Total/one_item'` selects a case.
package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/test-names/good"
)

func TestCart_Total(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{name: "no items sum to zero", prices: nil, want: 0},
		{name: "one item sums to its price", prices: []int{500}, want: 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := good.Cart{Prices: tc.prices}.Total()

			require.Equal(t, tc.want, got, "expected the cart's total")
		})
	}
}
