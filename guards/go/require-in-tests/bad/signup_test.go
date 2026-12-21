package bad_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/require-in-tests/bad"
)

// The test asserts with assert, so a failed check runs on into the
// next line; the double asserts with require, which calls t.FailNow
// and would end the wrong goroutine if Signup called save on one. A
// cleanup also starts a goroutine that asserts with require, which
// would end the wrong goroutine too.
func TestSignup(t *testing.T) {
	save := func(_ context.Context, email string) error {
		require.Equal(t, "ada@example.com", email, "expected the email to be saved")
		return nil
	}

	got, err := bad.Signup(t.Context(), save, "ada@example.com")

	t.Cleanup(func() {
		go func() {
			require.NoError(t, err, "expected no error from the cleanup goroutine")
		}()
	})

	assert.NoError(t, err, "expected no error")
	assert.Equal(t, "welcome ada@example.com", got, "expected a welcome")
}

// A struct double the test passes to code outside the test files is
// still a double when it starts with t.Helper().
type emailStore struct{ t *testing.T }

func (s *emailStore) Save(_ context.Context, email string) error {
	s.t.Helper()
	require.Equal(s.t, "ada@example.com", email, "expected the email to be saved")
	return nil
}

func TestSignupWithStructDouble(t *testing.T) {
	got, err := bad.SignupWith(t.Context(), &emailStore{t: t}, "ada@example.com")

	require.NoError(t, err, "expected no error")
	require.Equal(t, "welcome ada@example.com", got, "expected a welcome")
}
