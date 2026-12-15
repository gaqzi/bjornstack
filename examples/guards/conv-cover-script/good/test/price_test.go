package test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"example.com/guards/conv-cover-script/good/price"
)

func TestPrice_Gross(t *testing.T) {
	got := price.Gross(10000, 2500)

	require.Equal(t, 12500, got, "expected 25% VAT on 100.00 to make 125.00")
}
