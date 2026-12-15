// Passes testifylint checker suite-thelper.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type thelperSuite struct{ suite.Suite }

func TestTHelperSuite(t *testing.T) { suite.Run(t, new(thelperSuite)) }

func (s *thelperSuite) TestLength() {
	s.requireThreeBytes("abc")
}

func (s *thelperSuite) requireThreeBytes(in string) {
	s.T().Helper()
	s.Require().Len(in, 3, "expected three bytes")
}
