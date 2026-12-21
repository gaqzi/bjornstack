package good_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/require-in-tests/good"
)

var errUnexpectedCall = errors.New("unexpected call")

// The double reports with assert and returns an error the test file
// declares; the test body and its cleanup assert with require.
func TestSignup(t *testing.T) {
	save := func(_ context.Context, email string) error {
		if !assert.Equal(t, "ada@example.com", email, "expected the email to be saved") {
			return errUnexpectedCall
		}
		return nil
	}

	got, err := good.Signup(t.Context(), save, "ada@example.com")

	t.Cleanup(func() {
		require.NotEmpty(t, got, "expected the welcome to still be set at cleanup")
	})

	require.NoError(t, err, "expected no error")
	require.Equal(t, "welcome ada@example.com", got, "expected a welcome")
}
