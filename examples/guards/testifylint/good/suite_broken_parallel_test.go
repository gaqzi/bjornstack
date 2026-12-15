// Passes testifylint checker suite-broken-parallel.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type brokenParallelSuite struct{ suite.Suite }

func TestBrokenParallelSuite(t *testing.T) { suite.Run(t, new(brokenParallelSuite)) }

func (s *brokenParallelSuite) TestLength() {
	s.Require().Len("abc", 3, "expected three bytes")
}
