// Rule: languages/go.md bb-infra, catalog b-bb-suite-require. A suite's
// assertions go through s.Require(): s.Equal and s.NoError behave like
// assert, so the test runs on after a failed check and reports a pile
// of follow-on failures instead of the first one.
package bad_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
)

type StoreSuite struct {
	suite.Suite
	dir string
}

func (s *StoreSuite) SetupSuite() {
	s.dir = s.T().TempDir()
}

func (s *StoreSuite) TestStore_Write() {
	path := filepath.Join(s.dir, "note")

	err := os.WriteFile(path, []byte("hello"), 0o600)
	s.NoError(err)

	got, err := os.ReadFile(path)
	s.Assert().NoError(err)
	s.Equal("hello", string(got))
	s.Lenf(got, 5, "expected %d bytes", 5)
}

func TestStoreSuite(t *testing.T) {
	suite.Run(t, new(StoreSuite))
}
