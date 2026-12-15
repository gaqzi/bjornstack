// Passes testifylint checker suite-dont-use-pkg.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type dontUsePkgSuite struct{ suite.Suite }

func TestDontUsePkgSuite(t *testing.T) { suite.Run(t, new(dontUsePkgSuite)) }

func (s *dontUsePkgSuite) TestLength() {
	s.Require().Len("abc", 3, "expected three bytes")
}
