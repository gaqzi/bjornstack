// Breaks testifylint checker suite-extra-assert-call.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package bad_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type extraAssertCallSuite struct{ suite.Suite }

func TestExtraAssertCallSuite(t *testing.T) { suite.Run(t, new(extraAssertCallSuite)) }

// mode: require, so s.Len (assert semantics) is flagged.
func (s *extraAssertCallSuite) TestLength() {
	s.Len("abc", 3, "expected three bytes")
}
