package a

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFind(t *testing.T) {
	err := Find("ada")

	require.ErrorIs(t, err, &NotFoundError{}) // want `ErrorIs with a fresh \*NotFoundError never matches`
}

func TestFindAs(t *testing.T) {
	var target *NotFoundError

	require.ErrorAs(t, Find("ada"), &target)
}
