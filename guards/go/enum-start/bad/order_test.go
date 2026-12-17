package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"example.com/guards/enum-start/bad"
)

func TestOrder_Validate(t *testing.T) {
	err := bad.Order{ID: "o-1"}.Validate()

	require.Error(t, err, "expected an order with no status to be invalid")
}
