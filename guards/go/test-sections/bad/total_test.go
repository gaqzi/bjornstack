package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/test-sections/bad"
)

// b-test-sections: Arrange/Act/Assert comments name the sections.
func TestTotal_TwoPrices(t *testing.T) {
	// Arrange
	prices := []int{3, 4}

	// Act
	got := bad.Total(prices)

	// Assert
	require.Equal(t, 7, got)
}

// b-test-sections: Given/When/Then comments, with text after a colon,
// and a joined "When/Then".
func TestTotal_Empty(t *testing.T) {
	// Given: no prices
	var prices []int

	// When/Then
	require.Equal(t, 0, bad.Total(prices))
}
