package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/err-pointer/bad"
)

// Shows both traps at run time: Value returns a non-nil error for a key
// that exists, and IsNotFound is false for a real NotFoundError.
func TestStore_Value(t *testing.T) {
	_, err := bad.NewStore(map[string]string{"a": "1"}).Value("a")

	require.Error(t, err, "expected the nil *NotFoundError to arrive as a non-nil error")
	require.False(t, bad.IsNotFound(&bad.NotFoundError{Key: "b"}), "expected the fresh pointer never to match")
}
