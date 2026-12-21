package good_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/no-test-logic/good"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		name         string
		cents        int
		assertError  func(*testing.T, error)
		assertResult func(*testing.T, string)
	}{
		{
			name:         "whole and cents",
			cents:        1234,
			assertError:  noError,
			assertResult: equals("12.34"),
		},
		{
			name:         "cents below ten keep a leading zero",
			cents:        5,
			assertError:  noError,
			assertResult: equals("0.05"),
		},
		{
			name:         "a negative price is rejected",
			cents:        -1,
			assertError:  isNegative,
			assertResult: equals(""),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := good.Format(tc.cents)

			tc.assertError(t, err)
			tc.assertResult(t, got)
		})
	}
}

func noError(t *testing.T, err error) {
	t.Helper()
	require.NoError(t, err, "expected no error")
}

func isNegative(t *testing.T, err error) {
	t.Helper()
	require.ErrorIs(t, err, good.ErrNegative, "expected a negative price to be rejected")
}

func equals(want string) func(*testing.T, string) {
	return func(t *testing.T, got string) {
		t.Helper()
		require.Equal(t, want, got, "expected the formatted price to match")
	}
}
