package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/good"
)

func TestGet(t *testing.T) {
	var nf *good.NotFoundError
	require.ErrorAs(t, good.Get("a"), &nf, "expected a *NotFoundError")
}

func TestPut(t *testing.T) {
	var ce *good.ConflictError
	require.ErrorAs(t, good.Put("a"), &ce, "expected a *ConflictError")
}

func TestIsNotFound(t *testing.T) {
	require.True(t, good.IsNotFound(good.Get("a")), "expected Get's error to be a not-found")
}
