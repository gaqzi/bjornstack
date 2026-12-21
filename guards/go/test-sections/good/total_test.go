package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/test-sections/good"
)

func TestTotal_TwoPrices(t *testing.T) {
	prices := []int{3, 4}

	got := good.Total(prices)

	require.Equal(t, 7, got)
}

func TestTotal_Empty(t *testing.T) {
	// When the list is empty, Total must not index into it.
	var prices []int

	got := good.Total(prices)

	require.Equal(t, 0, got)
}
