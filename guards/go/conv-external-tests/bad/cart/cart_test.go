package cart_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/bad/cart"
)

func TestCart_Add(t *testing.T) {
	c := cart.New()

	c.Add(100, 2)

	require.Equal(t, 1, c.Lines(), "expected one line")
}

func TestDiscount(t *testing.T) {
	require.Equal(t, 10, cart.Discount(100), "expected a tenth off")
}
