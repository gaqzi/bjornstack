package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/enum-start/good"
)

func TestOrder_Validate(t *testing.T) {
	err := good.Order{ID: "o-1"}.Validate()

	require.Error(t, err, "expected an order with no status to be invalid")
}
