// Passes testifylint checker suite-extra-assert-call.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type extraAssertCallSuite struct{ suite.Suite }

func TestExtraAssertCallSuite(t *testing.T) { suite.Run(t, new(extraAssertCallSuite)) }

func (s *extraAssertCallSuite) TestLength() {
	s.Require().Len("abc", 3, "expected three bytes")
}
