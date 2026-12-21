// Rule: languages/go.md test-names, catalog b-test-names. TestCart_total
// spells the method in lower case, and two case names hold '/', which
// -run reads as a nesting level: `-run 'TestTotal/^one_item$'` selects
// "one item/no discount" as if it were a case named "one item".
// TestTotal names no type, yet passes: the analyzer cannot tell it
// from a test of a plain function Total (see README).
package bad_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/test-names/bad"
)

func TestTotal(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{name: "empty cart is 0", prices: nil, want: 0},
		{name: "one item/no discount", prices: []int{500}, want: 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := bad.Cart{Prices: tc.prices}.Total()

			if got != tc.want {
				t.Errorf("expected total %d, got %d", tc.want, got)
			}
		})
	}
}

func TestCart_total(t *testing.T) {
	t.Run("sum 1+1/2", func(t *testing.T) {
		got := bad.Cart{Prices: []int{1, 1}}.Total()

		if got != 2 {
			t.Errorf("expected total 2, got %d", got)
		}
	})
}
