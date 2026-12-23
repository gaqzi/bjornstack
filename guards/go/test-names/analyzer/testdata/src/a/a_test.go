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

func TestTotal_lowercase(t *testing.T) {}

func Test_Total(t *testing.T) {} // want `test Test_Total is not named`

func TestCart_Total_Empty(t *testing.T) {} // want `test TestCart_Total_Empty is not named`

func TestMain(m *testing.M) { m.Run() }

func BenchmarkCart_total(b *testing.B) {}

// A sentence after the subject, or after the method.

func TestServer_ids_continue_after_a_restart(t *testing.T) {}

func TestLog_Append_a_failed_write_leaves_the_file_as_it_was(t *testing.T) {}

func TestReports_reads_the_log_under_XDG_STATE_HOME_without_log(t *testing.T) {}

func TestCart_Total_Empty_is_zero(t *testing.T) {}

func TestRun_Tailscale_is_missing(t *testing.T) {}

func TestServer_204_responses(t *testing.T) {}

func TestServer_204(t *testing.T) {} // want `test TestServer_204 is not named`

func TestServer_204_OK(t *testing.T) {} // want `test TestServer_204_OK is not named`

// A subject that does not start with a capital.

func Testfoo_bar_baz(t *testing.T) {} // want `test Testfoo_bar_baz is not named`

// An empty part, with a lower-case word present.

func TestCart__total_is_zero(t *testing.T) {} // want `test TestCart__total_is_zero is not named`

func TestCart_(t *testing.T) {} // want `test TestCart_ is not named`

func TestCart_total_is_zero_(t *testing.T) {} // want `test TestCart_total_is_zero_ is not named`

// A method in lower case.

func TestCart_total(t *testing.T) {} // want `test TestCart_total is not named Test<Type>_<Method> \(test-names\)`

func TestCart_reset(t *testing.T) {} // want `test TestCart_reset is not named`

func TestBasket_total(t *testing.T) {} // want `test TestBasket_total is not named`

func TestPricer_price(t *testing.T) {} // want `test TestPricer_price is not named`

func TestStack_push(t *testing.T) {} // want `test TestStack_push is not named`

func TestShelf_width(t *testing.T) {} // want `test TestShelf_width is not named`

// A method whose first letter is a capital outside ASCII.

func TestCart_Ändra(t *testing.T) {}

// Names that only look like a method in lower case.

func TestCart_TOTAL(t *testing.T) {}

func TestCart_totals(t *testing.T) {}

func TestCart_total_is_zero(t *testing.T) {}

func TestCart_Total_reset(t *testing.T) {}

func TestCart_add(t *testing.T) {}

func TestCart_clearall(t *testing.T) {}

func TestBox_size(t *testing.T) {}

func TestWishlist_total(t *testing.T) {}

func TestDefault_total(t *testing.T) {}

func TestNewCart_total(t *testing.T) {}
