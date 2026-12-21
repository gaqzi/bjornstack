package cart_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/cart"
)

func TestCart_Total(t *testing.T) {
	c := cart.New()
	c.Add(100, 2)

	total := c.Total()

	require.Equal(t, 180, total, "expected the lines less a tenth")
}
