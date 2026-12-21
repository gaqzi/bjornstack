// Passes a-no-gocmp-prod: the test compares with require (depguard rule no-cmpopts-in-tests).
// Catalog row a-no-gocmp-prod (guards/go/catalog.md), source go.md test-protobuf, err-equate-errors.

package good_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/depguard/good"
	"github.com/stretchr/testify/require"
)

func TestValidate(t *testing.T) {
	err := good.Validate(good.Order{})

	require.ErrorIs(t, err, good.ErrNoItems, "expected no items")
}
