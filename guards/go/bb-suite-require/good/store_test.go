// Follows languages/go.md bb-infra, catalog b-bb-suite-require: every
// suite assertion goes through s.Require(), so the first failed check
// stops the test.
package good_test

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
	path := s.writeNote("hello")

	got, err := os.ReadFile(path)
	s.Require().NoError(err)
	s.Require().Equal("hello", string(got), "expected the note to read back as written")
}

// writeNote is a suite helper; calling it is not an assertion and is
// not reported.
func (s *StoreSuite) writeNote(text string) string {
	s.T().Helper()
	path := filepath.Join(s.dir, "note")
	err := os.WriteFile(path, []byte(text), 0o600)
	s.Require().NoError(err, "setup: write note")
	return path
}

func TestStoreSuite(t *testing.T) {
	suite.Run(t, new(StoreSuite))
}
