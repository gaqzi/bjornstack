// Passes testifylint checker suite-method-signature.
// Catalog row a-testifylint (docs/guards/go-catalog.md), source go.md
// testify-traps, err-test-identity, test-require.

package good_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type methodSignatureSuite struct{ suite.Suite }

func TestMethodSignatureSuite(t *testing.T) { suite.Run(t, new(methodSignatureSuite)) }

func (s *methodSignatureSuite) BeforeTest(suiteName, testName string) {}

func (s *methodSignatureSuite) TestLength() {
	s.Require().Len("abc", 3, "expected three bytes")
}
