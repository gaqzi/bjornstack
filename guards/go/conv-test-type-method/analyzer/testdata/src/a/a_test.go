package a

import "testing"

const named = "an order total of zero"

func TestOrder_Total(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{name: "an empty cart sums to zero", want: 0},
		{name: "order with two lines sums both", want: 2}, // want `case name "order with two lines sums both" repeats "order", which TestOrder_Total already says \(test-case-names\)`
		{name: "the TOTAL counts every line", want: 3},    // want `repeats "total"`
		{name: "totals are not words it knows", want: 4},
		{name: "re-ordering keeps the sum", want: 5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {})
	}
	t.Run(named, func(t *testing.T) {}) // want `repeats "order"`
	t.Run("a single line returns its price", func(t *testing.T) {
		t.Run("Total_of_one", func(t *testing.T) {}) // want `repeats "total"`
	})
}

func TestLineItem_Total(t *testing.T) {
	t.Run("a line item with no quantity is zero", func(t *testing.T) {}) // want `repeats "line item"`
	t.Run("a line with no quantity is zero", func(t *testing.T) {})
	t.Run("an item with no quantity is zero", func(t *testing.T) {})
}

func TestParse(t *testing.T) {
	t.Run("parse an empty string", func(t *testing.T) {}) // want `repeats "parse"`
	t.Run("an empty string is an error", func(t *testing.T) {})
}

func TestHTTPClient_Do(t *testing.T) {
	t.Run("an http client timeout is returned", func(t *testing.T) {}) // want `repeats "http client"`
	t.Run("an http error is returned", func(t *testing.T) {})
}

func helper(t *testing.T) {
	t.Run("order helper is not judged", func(t *testing.T) {})
}

// Words of the sentence are not judged.

func TestLog_Append_a_failed_write_leaves_the_file_as_it_was(t *testing.T) {
	t.Run("a failed sync", func(t *testing.T) {})
	t.Run("an append after a failed sync", func(t *testing.T) {}) // want `repeats "append"`
	t.Run("a log with no space", func(t *testing.T) {})           // want `repeats "log"`
}

func TestCart_total(t *testing.T) {
	t.Run("total of nothing", func(t *testing.T) {})
	t.Run("an empty cart", func(t *testing.T) {}) // want `repeats "cart"`
}

func TestCart_Total_Empty(t *testing.T) {
	t.Run("empty", func(t *testing.T) {})
	t.Run("a total of nothing", func(t *testing.T) {}) // want `repeats "total"`
}

func TestServer_204_responses(t *testing.T) {
	t.Run("a 204 is sent", func(t *testing.T) {})
}

func TestBasket__Total(t *testing.T) {
	t.Run("total of nothing", func(t *testing.T) {})
}

func Test_Total(t *testing.T) {
	t.Run("total of nothing", func(t *testing.T) {}) // want `repeats "total"`
}
