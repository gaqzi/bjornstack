package cart_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/bb-file-header/good/cart"
)

// Unit tests are outside the black-box path, so this file needs no
// header and the analyzer does not look at it.
func TestTotal(t *testing.T) {
	got := cart.Total()

	require.Equal(t, 0, got, "expected an empty cart to total 0")
}
