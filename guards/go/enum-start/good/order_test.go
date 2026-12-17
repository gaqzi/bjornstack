package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"example.com/guards/enum-start/good"
)

func TestOrder_Validate(t *testing.T) {
	err := good.Order{ID: "o-1"}.Validate()

	require.Error(t, err, "expected an order with no status to be invalid")
}
