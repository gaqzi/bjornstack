// Rule: languages/go.md coord-doubles, catalog b-mock-test-t. The mock
// is never given .Test(t), so a call the test did not set up panics
// inside the code under test instead of failing the test with the
// mock's report.
package bad_test

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/mock-test-t/bad"
)

type mailer struct{ mock.Mock }

func (m *mailer) Send(to, subject string) error {
	return m.Called(to, subject).Error(0)
}

func TestWelcome(t *testing.T) {
	m := &mailer{}
	m.On("Send", "ada@example.com", "Welcome").Return(nil).Once()

	err := bad.Welcome(m, "ada@example.com")

	require.NoError(t, err)
}
