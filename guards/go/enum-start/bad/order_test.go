package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/enum-start/bad"
)

func TestOrder_Validate(t *testing.T) {
	err := bad.Order{ID: "o-1"}.Validate()

	require.Error(t, err, "expected an order with no status to be invalid")
}
