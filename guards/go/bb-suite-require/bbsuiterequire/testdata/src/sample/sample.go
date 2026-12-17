package sample

import "github.com/stretchr/testify/suite"

type S struct{ suite.Suite }

func (s *S) helper() {}

func (s *S) TestFlagged() {
	s.Assert().Equal(1, 1) // want `b-bb-suite-require: assert through s.Require\(\).Equal, not s.Assert\(\) \(go.md bb-infra\)`
	s.Assert().Lenf("x")   // want `b-bb-suite-require: assert through s.Require\(\).Lenf, not s.Assert\(\) \(go.md bb-infra\)`
	s.Equal(1, 1)          // want `b-bb-suite-require: assert through s.Require\(\).Equal, since s.Equal behaves like assert \(go.md bb-infra\)`
	s.NoError(nil)         // want `b-bb-suite-require: assert through s.Require\(\).NoError, since s.NoError behaves like assert \(go.md bb-infra\)`
	s.Lenf("x")            // want `b-bb-suite-require: assert through s.Require\(\).Lenf, since s.Lenf behaves like assert \(go.md bb-infra\)`
}

func (s *S) TestOther(o *S) {
	o.Equal(1, 1) // want `b-bb-suite-require: assert through o.Require\(\).Equal, since o.Equal behaves like assert \(go.md bb-infra\)`
}

func (s *S) TestAllowed() {
	s.Require().Equal(1, 1)
	s.Require().NoError(nil)
	_ = s.T()
	s.Run("sub", func() {})
	s.helper()
	a := s.Assert()
	a.Equal(1, 1)
}

type plain struct{}

func (plain) Equal(a, b interface{}) {}

func notSuite(p plain) {
	p.Equal(1, 1)
}
