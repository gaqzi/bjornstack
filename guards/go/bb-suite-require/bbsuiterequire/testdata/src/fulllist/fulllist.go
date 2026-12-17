package fulllist

import "github.com/stretchr/testify/suite"

type S struct{ suite.Suite }

func (s *S) TestAll() {
	s.Condition()           // want `b-bb-suite-require: assert through s.Require\(\).Condition, since s.Condition behaves like assert \(go.md bb-infra\)`
	s.Contains()            // want `b-bb-suite-require: assert through s.Require\(\).Contains, since s.Contains behaves like assert \(go.md bb-infra\)`
	s.DirExists()           // want `b-bb-suite-require: assert through s.Require\(\).DirExists, since s.DirExists behaves like assert \(go.md bb-infra\)`
	s.ElementsMatch()       // want `b-bb-suite-require: assert through s.Require\(\).ElementsMatch, since s.ElementsMatch behaves like assert \(go.md bb-infra\)`
	s.Empty()               // want `b-bb-suite-require: assert through s.Require\(\).Empty, since s.Empty behaves like assert \(go.md bb-infra\)`
	s.Equal()               // want `b-bb-suite-require: assert through s.Require\(\).Equal, since s.Equal behaves like assert \(go.md bb-infra\)`
	s.EqualError()          // want `b-bb-suite-require: assert through s.Require\(\).EqualError, since s.EqualError behaves like assert \(go.md bb-infra\)`
	s.EqualExportedValues() // want `b-bb-suite-require: assert through s.Require\(\).EqualExportedValues, since s.EqualExportedValues behaves like assert \(go.md bb-infra\)`
	s.EqualValues()         // want `b-bb-suite-require: assert through s.Require\(\).EqualValues, since s.EqualValues behaves like assert \(go.md bb-infra\)`
	s.Error()               // want `b-bb-suite-require: assert through s.Require\(\).Error, since s.Error behaves like assert \(go.md bb-infra\)`
	s.ErrorAs()             // want `b-bb-suite-require: assert through s.Require\(\).ErrorAs, since s.ErrorAs behaves like assert \(go.md bb-infra\)`
	s.ErrorContains()       // want `b-bb-suite-require: assert through s.Require\(\).ErrorContains, since s.ErrorContains behaves like assert \(go.md bb-infra\)`
	s.ErrorIs()             // want `b-bb-suite-require: assert through s.Require\(\).ErrorIs, since s.ErrorIs behaves like assert \(go.md bb-infra\)`
	s.Eventually()          // want `b-bb-suite-require: assert through s.Require\(\).Eventually, since s.Eventually behaves like assert \(go.md bb-infra\)`
	s.EventuallyWithT()     // want `b-bb-suite-require: assert through s.Require\(\).EventuallyWithT, since s.EventuallyWithT behaves like assert \(go.md bb-infra\)`
	s.Exactly()             // want `b-bb-suite-require: assert through s.Require\(\).Exactly, since s.Exactly behaves like assert \(go.md bb-infra\)`
	s.Fail()                // want `b-bb-suite-require: assert through s.Require\(\).Fail, since s.Fail behaves like assert \(go.md bb-infra\)`
	s.FailNow()             // want `b-bb-suite-require: assert through s.Require\(\).FailNow, since s.FailNow behaves like assert \(go.md bb-infra\)`
	s.False()               // want `b-bb-suite-require: assert through s.Require\(\).False, since s.False behaves like assert \(go.md bb-infra\)`
	s.FileExists()          // want `b-bb-suite-require: assert through s.Require\(\).FileExists, since s.FileExists behaves like assert \(go.md bb-infra\)`
	s.Greater()             // want `b-bb-suite-require: assert through s.Require\(\).Greater, since s.Greater behaves like assert \(go.md bb-infra\)`
	s.GreaterOrEqual()      // want `b-bb-suite-require: assert through s.Require\(\).GreaterOrEqual, since s.GreaterOrEqual behaves like assert \(go.md bb-infra\)`
	s.HTTPBodyContains()    // want `b-bb-suite-require: assert through s.Require\(\).HTTPBodyContains, since s.HTTPBodyContains behaves like assert \(go.md bb-infra\)`
	s.HTTPBodyNotContains() // want `b-bb-suite-require: assert through s.Require\(\).HTTPBodyNotContains, since s.HTTPBodyNotContains behaves like assert \(go.md bb-infra\)`
	s.HTTPError()           // want `b-bb-suite-require: assert through s.Require\(\).HTTPError, since s.HTTPError behaves like assert \(go.md bb-infra\)`
	s.HTTPRedirect()        // want `b-bb-suite-require: assert through s.Require\(\).HTTPRedirect, since s.HTTPRedirect behaves like assert \(go.md bb-infra\)`
	s.HTTPStatusCode()      // want `b-bb-suite-require: assert through s.Require\(\).HTTPStatusCode, since s.HTTPStatusCode behaves like assert \(go.md bb-infra\)`
	s.HTTPSuccess()         // want `b-bb-suite-require: assert through s.Require\(\).HTTPSuccess, since s.HTTPSuccess behaves like assert \(go.md bb-infra\)`
	s.Implements()          // want `b-bb-suite-require: assert through s.Require\(\).Implements, since s.Implements behaves like assert \(go.md bb-infra\)`
	s.InDelta()             // want `b-bb-suite-require: assert through s.Require\(\).InDelta, since s.InDelta behaves like assert \(go.md bb-infra\)`
	s.InDeltaMapValues()    // want `b-bb-suite-require: assert through s.Require\(\).InDeltaMapValues, since s.InDeltaMapValues behaves like assert \(go.md bb-infra\)`
	s.InDeltaSlice()        // want `b-bb-suite-require: assert through s.Require\(\).InDeltaSlice, since s.InDeltaSlice behaves like assert \(go.md bb-infra\)`
	s.InEpsilon()           // want `b-bb-suite-require: assert through s.Require\(\).InEpsilon, since s.InEpsilon behaves like assert \(go.md bb-infra\)`
	s.InEpsilonSlice()      // want `b-bb-suite-require: assert through s.Require\(\).InEpsilonSlice, since s.InEpsilonSlice behaves like assert \(go.md bb-infra\)`
	s.IsDecreasing()        // want `b-bb-suite-require: assert through s.Require\(\).IsDecreasing, since s.IsDecreasing behaves like assert \(go.md bb-infra\)`
	s.IsIncreasing()        // want `b-bb-suite-require: assert through s.Require\(\).IsIncreasing, since s.IsIncreasing behaves like assert \(go.md bb-infra\)`
	s.IsNonDecreasing()     // want `b-bb-suite-require: assert through s.Require\(\).IsNonDecreasing, since s.IsNonDecreasing behaves like assert \(go.md bb-infra\)`
	s.IsNonIncreasing()     // want `b-bb-suite-require: assert through s.Require\(\).IsNonIncreasing, since s.IsNonIncreasing behaves like assert \(go.md bb-infra\)`
	s.IsNotType()           // want `b-bb-suite-require: assert through s.Require\(\).IsNotType, since s.IsNotType behaves like assert \(go.md bb-infra\)`
	s.IsType()              // want `b-bb-suite-require: assert through s.Require\(\).IsType, since s.IsType behaves like assert \(go.md bb-infra\)`
	s.JSONEq()              // want `b-bb-suite-require: assert through s.Require\(\).JSONEq, since s.JSONEq behaves like assert \(go.md bb-infra\)`
	s.Len()                 // want `b-bb-suite-require: assert through s.Require\(\).Len, since s.Len behaves like assert \(go.md bb-infra\)`
	s.Less()                // want `b-bb-suite-require: assert through s.Require\(\).Less, since s.Less behaves like assert \(go.md bb-infra\)`
	s.LessOrEqual()         // want `b-bb-suite-require: assert through s.Require\(\).LessOrEqual, since s.LessOrEqual behaves like assert \(go.md bb-infra\)`
	s.Negative()            // want `b-bb-suite-require: assert through s.Require\(\).Negative, since s.Negative behaves like assert \(go.md bb-infra\)`
	s.Never()               // want `b-bb-suite-require: assert through s.Require\(\).Never, since s.Never behaves like assert \(go.md bb-infra\)`
	s.Nil()                 // want `b-bb-suite-require: assert through s.Require\(\).Nil, since s.Nil behaves like assert \(go.md bb-infra\)`
	s.NoDirExists()         // want `b-bb-suite-require: assert through s.Require\(\).NoDirExists, since s.NoDirExists behaves like assert \(go.md bb-infra\)`
	s.NoError()             // want `b-bb-suite-require: assert through s.Require\(\).NoError, since s.NoError behaves like assert \(go.md bb-infra\)`
	s.NoFileExists()        // want `b-bb-suite-require: assert through s.Require\(\).NoFileExists, since s.NoFileExists behaves like assert \(go.md bb-infra\)`
	s.NotContains()         // want `b-bb-suite-require: assert through s.Require\(\).NotContains, since s.NotContains behaves like assert \(go.md bb-infra\)`
	s.NotElementsMatch()    // want `b-bb-suite-require: assert through s.Require\(\).NotElementsMatch, since s.NotElementsMatch behaves like assert \(go.md bb-infra\)`
	s.NotEmpty()            // want `b-bb-suite-require: assert through s.Require\(\).NotEmpty, since s.NotEmpty behaves like assert \(go.md bb-infra\)`
	s.NotEqual()            // want `b-bb-suite-require: assert through s.Require\(\).NotEqual, since s.NotEqual behaves like assert \(go.md bb-infra\)`
	s.NotEqualValues()      // want `b-bb-suite-require: assert through s.Require\(\).NotEqualValues, since s.NotEqualValues behaves like assert \(go.md bb-infra\)`
	s.NotErrorAs()          // want `b-bb-suite-require: assert through s.Require\(\).NotErrorAs, since s.NotErrorAs behaves like assert \(go.md bb-infra\)`
	s.NotErrorIs()          // want `b-bb-suite-require: assert through s.Require\(\).NotErrorIs, since s.NotErrorIs behaves like assert \(go.md bb-infra\)`
	s.NotImplements()       // want `b-bb-suite-require: assert through s.Require\(\).NotImplements, since s.NotImplements behaves like assert \(go.md bb-infra\)`
	s.NotNil()              // want `b-bb-suite-require: assert through s.Require\(\).NotNil, since s.NotNil behaves like assert \(go.md bb-infra\)`
	s.NotPanics()           // want `b-bb-suite-require: assert through s.Require\(\).NotPanics, since s.NotPanics behaves like assert \(go.md bb-infra\)`
	s.NotRegexp()           // want `b-bb-suite-require: assert through s.Require\(\).NotRegexp, since s.NotRegexp behaves like assert \(go.md bb-infra\)`
	s.NotSame()             // want `b-bb-suite-require: assert through s.Require\(\).NotSame, since s.NotSame behaves like assert \(go.md bb-infra\)`
	s.NotSubset()           // want `b-bb-suite-require: assert through s.Require\(\).NotSubset, since s.NotSubset behaves like assert \(go.md bb-infra\)`
	s.NotZero()             // want `b-bb-suite-require: assert through s.Require\(\).NotZero, since s.NotZero behaves like assert \(go.md bb-infra\)`
	s.Panics()              // want `b-bb-suite-require: assert through s.Require\(\).Panics, since s.Panics behaves like assert \(go.md bb-infra\)`
	s.PanicsWithError()     // want `b-bb-suite-require: assert through s.Require\(\).PanicsWithError, since s.PanicsWithError behaves like assert \(go.md bb-infra\)`
	s.PanicsWithValue()     // want `b-bb-suite-require: assert through s.Require\(\).PanicsWithValue, since s.PanicsWithValue behaves like assert \(go.md bb-infra\)`
	s.Positive()            // want `b-bb-suite-require: assert through s.Require\(\).Positive, since s.Positive behaves like assert \(go.md bb-infra\)`
	s.Regexp()              // want `b-bb-suite-require: assert through s.Require\(\).Regexp, since s.Regexp behaves like assert \(go.md bb-infra\)`
	s.Same()                // want `b-bb-suite-require: assert through s.Require\(\).Same, since s.Same behaves like assert \(go.md bb-infra\)`
	s.Subset()              // want `b-bb-suite-require: assert through s.Require\(\).Subset, since s.Subset behaves like assert \(go.md bb-infra\)`
	s.True()                // want `b-bb-suite-require: assert through s.Require\(\).True, since s.True behaves like assert \(go.md bb-infra\)`
	s.WithinDuration()      // want `b-bb-suite-require: assert through s.Require\(\).WithinDuration, since s.WithinDuration behaves like assert \(go.md bb-infra\)`
	s.WithinRange()         // want `b-bb-suite-require: assert through s.Require\(\).WithinRange, since s.WithinRange behaves like assert \(go.md bb-infra\)`
	s.YAMLEq()              // want `b-bb-suite-require: assert through s.Require\(\).YAMLEq, since s.YAMLEq behaves like assert \(go.md bb-infra\)`
	s.Zero()                // want `b-bb-suite-require: assert through s.Require\(\).Zero, since s.Zero behaves like assert \(go.md bb-infra\)`
}
