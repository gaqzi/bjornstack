package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/bad"
)

// Breaks err-as-pointer in a test: require.ErrorAs into a value.
// Flagged by testifylint's error-is-as (go vet does not know testify).
func TestGet(t *testing.T) {
	var nf bad.NotFoundError
	require.ErrorAs(t, bad.Get("a"), &nf, "expected a NotFoundError")
}
