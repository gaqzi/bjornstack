// Passes a-paralleltest-bb for a testify suite: the launcher calls
// t.Parallel, so the suite runs beside other black-box tests, and its
// methods do not, as testify runs them serially (go.md test-isolation,
// bb-infra). Without the launcher's t.Parallel paralleltest reports
// "Function TestGreetSuite missing the call to method parallel".
// Catalog row a-paralleltest-bb (docs/guards/go-catalog.md).

package test_test

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type greetSuite struct{ suite.Suite }

func TestGreetSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(greetSuite))
}

func (s *greetSuite) TestGreet() {
	got := greet(s.T(), "ada")

	s.Require().Equal("hello, ada\n", got, "expected a greeting")
}
