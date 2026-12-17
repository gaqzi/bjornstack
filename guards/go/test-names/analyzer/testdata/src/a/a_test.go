package a

import "testing"

func TestCart_Total(t *testing.T) {
	t.Run("an empty cart sums to zero", func(t *testing.T) {})
	t.Run("a cart/with a slash", func(t *testing.T) {})  // want `case name "a cart/with a slash" holds '/'`
	t.Run("a bell\a in the name", func(t *testing.T) {}) // want `non-printing character U\+0007`

	tests := []struct {
		name string
	}{
		{name: "one item sums to its price"},
		{name: "two items / one discount"}, // want `case name "two items / one discount" holds '/'`
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {})
	}
}

const slashed = "a/b"

func TestCart(t *testing.T) {
	t.Run(slashed, func(t *testing.T) {}) // want `case name "a/b" holds '/'`
}

func TestTotal_lowercase(t *testing.T) {} // want `test TestTotal_lowercase is not named`

func Test_Total(t *testing.T) {} // want `test Test_Total is not named`

func TestCart_Total_Empty(t *testing.T) {} // want `test TestCart_Total_Empty is not named`

func TestMain(m *testing.M) { m.Run() }

func BenchmarkCart_total(b *testing.B) {}
