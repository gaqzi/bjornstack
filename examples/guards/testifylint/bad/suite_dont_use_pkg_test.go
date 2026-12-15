// Breaks testifylint checker suite-dont-use-pkg.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type dontUsePkgSuite struct{ suite.Suite }

func TestDontUsePkgSuite(t *testing.T) { suite.Run(t, new(dontUsePkgSuite)) }

func (s *dontUsePkgSuite) TestLength() {
	require.Len(s.T(), "abc", 3, "expected three bytes")
}
