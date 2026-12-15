// Passes testifylint checker suite-subtest-run.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type subtestRunSuite struct{ suite.Suite }

func TestSubtestRunSuite(t *testing.T) { suite.Run(t, new(subtestRunSuite)) }

func (s *subtestRunSuite) TestLength() {
	s.Run("a short word", func() {
		s.Require().Len("abc", 3, "expected three bytes")
	})
}
