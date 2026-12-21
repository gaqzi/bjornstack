package pricing_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/goleak-present/good/pricing"
)

func TestTotal_TwoPrices(t *testing.T) {
	got := pricing.Total([]int{3, 4})

	require.Equal(t, 7, got)
}
