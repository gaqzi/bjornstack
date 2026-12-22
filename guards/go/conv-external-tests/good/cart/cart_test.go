package cart_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/cart"
	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/internal/testsetup"
	"github.com/gaqzi/bjornstack/guards/go/conv-external-tests/good/internal/testsetup/a"
)

func TestCart_Total(t *testing.T) {
	c := cart.New()
	c.Add(a.Price(), testsetup.Quantity())

	total := c.Total()

	require.Equal(t, 180, total, "expected the lines less a tenth")
}
