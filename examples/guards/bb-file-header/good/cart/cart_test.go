package cart_test

import (
	"testing"

	"example.com/guards/bb-file-header/good/cart"
)

// Unit tests are outside the black-box path, so this file needs no
// header and the analyzer does not look at it.
func TestTotal(t *testing.T) {
	got := cart.Total()

	if got != 0 {
		t.Errorf("expected total 0, got %d", got)
	}
}
