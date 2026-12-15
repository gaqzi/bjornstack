package a

import (
	"testing"

	"github.com/stretchr/testify/mock"
)

type mailer struct{ mock.Mock }

func (m *mailer) Send(to string) { m.Called(to) }

func newMailer(t *testing.T) *mailer {
	m := &mailer{}
	m.Test(t)
	return m
}

func TestNotifier_Notify(t *testing.T) {
	m := &mailer{}
	m.On("Send", "a@example.com").Return().Once() // want `mock m is set up with On but never given .Test\(t\)`
	m.On("Send", "b@example.com")
}

func TestNotifier_Tested(t *testing.T) {
	m := &mailer{}
	m.Test(t)
	m.On("Send", "a@example.com")
}

func TestNotifier_TestedAfterOn(t *testing.T) {
	m := new(mailer)
	m.On("Send", "a@example.com")
	m.Test(t)
}

func TestNotifier_Constructor(t *testing.T) {
	m := newMailer(t)
	m.On("Send", "a@example.com")
}

func TestNotifier_Subtest(t *testing.T) {
	t.Run("a mock set up inside a subtest is judged there", func(t *testing.T) {
		var m mailer
		m.On("Send", "a@example.com") // want `mock m is set up with On`
	})
}

func TestNotifier_Two(t *testing.T) {
	first, second := &mailer{}, &mailer{}
	first.Test(t)
	first.On("Send", "a@example.com")
	second.On("Send", "b@example.com") // want `mock second is set up with On`
}
