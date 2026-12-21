// Follows languages/go.md coord-doubles, catalog b-mock-test-t: the
// mock is given .Test(t) before use, so a call the test did not set up
// fails the test with the mock's report instead of panicking.
package good_test

import (
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/mock-test-t/good"
)

type mailer struct{ mock.Mock }

func newMailer(t *testing.T) *mailer {
	t.Helper()
	m := &mailer{}
	m.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}

func (m *mailer) Send(to, subject string) error {
	return m.Called(to, subject).Error(0)
}

func TestWelcome(t *testing.T) {
	m := newMailer(t)
	m.On("Send", "ada@example.com", "Welcome").Return(nil).Once()

	err := good.Welcome(m, "ada@example.com")

	require.NoError(t, err, "expected the welcome mail to send")
}

func TestWelcome_Inline(t *testing.T) {
	m := &mailer{}
	m.Test(t)
	m.On("Send", "bob@example.com", "Welcome").Return(nil).Once()

	err := good.Welcome(m, "bob@example.com")

	require.NoError(t, err, "expected the welcome mail to send")
}
