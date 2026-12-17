package pkgnames

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type S struct{ suite.Suite }

// Calls through a package name have the invalid type; none of them is
// a suite call.
func (s *S) TestPackageNamesAllowed() {
	t := s.T()
	require.NoError(t, nil)
	require.Equal(t, 1, 1)
	assert.NoError(t, nil)
	assert.Equal(t, 1, 1)
}

func TestPlainFunction(t *testing.T) {
	require.NoError(t, nil)
	assert.Equal(t, 1, 1)
}
