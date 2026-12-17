package receivers

import "github.com/stretchr/testify/suite"

type S struct{ suite.Suite }

func (s *S) child() *S { return s }

func get() *S { return &S{} }

func (s *S) TestCallReceivers() {
	get().Equal(1, 1)            // want `b-bb-suite-require: assert through get\(\).Require\(\).Equal, since get\(\).Equal behaves like assert \(go.md bb-infra\)`
	s.child().Equal(1, 1)        // want `b-bb-suite-require: assert through s.child\(\).Require\(\).Equal, since s.child\(\).Equal behaves like assert \(go.md bb-infra\)`
	get().Assert().Equal(1, 1)   // want `b-bb-suite-require: assert through get\(\).Require\(\).Equal, not get\(\).Assert\(\) \(go.md bb-infra\)`
	s.child().Assert().Lenf("x") // want `b-bb-suite-require: assert through s.child\(\).Require\(\).Lenf, not s.child\(\).Assert\(\) \(go.md bb-infra\)`
	get().Require().Equal(1, 1)
	_ = get().T()
}

func pointerReceiver() {
	p := &S{}
	p.Equal(1, 1)          // want `b-bb-suite-require: assert through p.Require\(\).Equal, since p.Equal behaves like assert \(go.md bb-infra\)`
	p.Assert().Equal(1, 1) // want `b-bb-suite-require: assert through p.Require\(\).Equal, not p.Assert\(\) \(go.md bb-infra\)`
}

// Only *S implements suite.TestingSuite, so a value receiver is not a
// suite call.
func valueReceiver() {
	var v S
	v.Equal(1, 1)
	v.Assert().Equal(1, 1)
}

func (s *S) EqualParts() {}

// A suite method whose name only starts with an assert method name is
// not an assert call.
func (s *S) TestNamePrefix() {
	s.EqualParts()
}
