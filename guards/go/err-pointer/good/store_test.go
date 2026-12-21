package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/err-pointer/good"
)

func TestStore_Get(t *testing.T) {
	_, err := good.NewStore(map[string]string{}).Get("b")

	var target *good.NotFoundError
	require.ErrorAs(t, err, &target, "expected a NotFoundError")
}
