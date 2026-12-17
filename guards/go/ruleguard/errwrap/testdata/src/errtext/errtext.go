package errtext

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type T struct{}

func (T) Errorf(string, ...any) {}

type notError struct{}

func (notError) Error() int { return 0 }

func compare(t T, err error, other notError) {
	require.Equal(t, "boom", err.Error())            // want `b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error\(\) \(go.md err-test-identity\)`
	require.Equal(t, err.Error(), "boom")            // want `b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error\(\) \(go.md err-test-identity\)`
	require.Equal(t, "boom", err.Error(), "message") // want `b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error\(\) \(go.md err-test-identity\)`
	assert.Equal(t, "boom", err.Error())             // want `b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error\(\) \(go.md err-test-identity\)`
	assert.Equal(t, err.Error(), "boom")             // want `b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error\(\) \(go.md err-test-identity\)`

	require.Equal(t, "boom", "bang")
	require.Equal(t, "boom", "bang", err.Error())
	require.Equal(t, 0, other.Error())
	require.EqualValues(t, "boom", err.Error())
	require.NoError(t, err)
}
