// Package mock is a stub of testify's mock for the analyzer tests.
package mock

type TestingT interface{ Errorf(string, ...any) }

type Call struct{}

func (c *Call) Return(args ...any) *Call { return c }
func (c *Call) Once() *Call              { return c }

type Mock struct{}

func (m *Mock) On(method string, args ...any) *Call { return nil }
func (m *Mock) Test(t TestingT)                     {}
func (m *Mock) Called(args ...any) []any            { return nil }
