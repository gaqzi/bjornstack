// Package suite is a stub of testify's suite package, with the
// methods the analyzer tests call.
package suite

import "testing"

type TestingSuite interface {
	T() *testing.T
	SetT(*testing.T)
}

// Assertions stands in for assert.Assertions, which Suite embeds.
type Assertions struct{}

// Requirements stands in for require.Assertions.
type Requirements struct{}

func (*Requirements) Equal(expected, actual interface{}, msgAndArgs ...interface{})        {}
func (*Requirements) NoError(err error, msgAndArgs ...interface{})                         {}
func (*Requirements) Lenf(object interface{}, length int, msg string, args ...interface{}) {}

type Suite struct {
	*Assertions
	require *Requirements
	t       *testing.T
}

func (s *Suite) T() *testing.T                  { return s.t }
func (s *Suite) SetT(t *testing.T)              { s.t = t }
func (s *Suite) Assert() *Assertions            { return s.Assertions }
func (s *Suite) Require() *Requirements         { return s.require }
func (s *Suite) Run(name string, f func()) bool { f(); return true }

func (*Assertions) Condition(args ...interface{})                        {}
func (*Assertions) Conditionf(msg string, args ...interface{})           {}
func (*Assertions) Contains(args ...interface{})                         {}
func (*Assertions) Containsf(msg string, args ...interface{})            {}
func (*Assertions) DirExists(args ...interface{})                        {}
func (*Assertions) DirExistsf(msg string, args ...interface{})           {}
func (*Assertions) ElementsMatch(args ...interface{})                    {}
func (*Assertions) ElementsMatchf(msg string, args ...interface{})       {}
func (*Assertions) Empty(args ...interface{})                            {}
func (*Assertions) Emptyf(msg string, args ...interface{})               {}
func (*Assertions) Equal(args ...interface{})                            {}
func (*Assertions) Equalf(msg string, args ...interface{})               {}
func (*Assertions) EqualError(args ...interface{})                       {}
func (*Assertions) EqualErrorf(msg string, args ...interface{})          {}
func (*Assertions) EqualExportedValues(args ...interface{})              {}
func (*Assertions) EqualExportedValuesf(msg string, args ...interface{}) {}
func (*Assertions) EqualValues(args ...interface{})                      {}
func (*Assertions) EqualValuesf(msg string, args ...interface{})         {}
func (*Assertions) Error(args ...interface{})                            {}
func (*Assertions) Errorf(msg string, args ...interface{})               {}
func (*Assertions) ErrorAs(args ...interface{})                          {}
func (*Assertions) ErrorAsf(msg string, args ...interface{})             {}
func (*Assertions) ErrorContains(args ...interface{})                    {}
func (*Assertions) ErrorContainsf(msg string, args ...interface{})       {}
func (*Assertions) ErrorIs(args ...interface{})                          {}
func (*Assertions) ErrorIsf(msg string, args ...interface{})             {}
func (*Assertions) Eventually(args ...interface{})                       {}
func (*Assertions) Eventuallyf(msg string, args ...interface{})          {}
func (*Assertions) EventuallyWithT(args ...interface{})                  {}
func (*Assertions) EventuallyWithTf(msg string, args ...interface{})     {}
func (*Assertions) Exactly(args ...interface{})                          {}
func (*Assertions) Exactlyf(msg string, args ...interface{})             {}
func (*Assertions) Fail(args ...interface{})                             {}
func (*Assertions) Failf(msg string, args ...interface{})                {}
func (*Assertions) FailNow(args ...interface{})                          {}
func (*Assertions) FailNowf(msg string, args ...interface{})             {}
func (*Assertions) False(args ...interface{})                            {}
func (*Assertions) Falsef(msg string, args ...interface{})               {}
func (*Assertions) FileExists(args ...interface{})                       {}
func (*Assertions) FileExistsf(msg string, args ...interface{})          {}
func (*Assertions) Greater(args ...interface{})                          {}
func (*Assertions) Greaterf(msg string, args ...interface{})             {}
func (*Assertions) GreaterOrEqual(args ...interface{})                   {}
func (*Assertions) GreaterOrEqualf(msg string, args ...interface{})      {}
func (*Assertions) HTTPBodyContains(args ...interface{})                 {}
func (*Assertions) HTTPBodyContainsf(msg string, args ...interface{})    {}
func (*Assertions) HTTPBodyNotContains(args ...interface{})              {}
func (*Assertions) HTTPBodyNotContainsf(msg string, args ...interface{}) {}
func (*Assertions) HTTPError(args ...interface{})                        {}
func (*Assertions) HTTPErrorf(msg string, args ...interface{})           {}
func (*Assertions) HTTPRedirect(args ...interface{})                     {}
func (*Assertions) HTTPRedirectf(msg string, args ...interface{})        {}
func (*Assertions) HTTPStatusCode(args ...interface{})                   {}
func (*Assertions) HTTPStatusCodef(msg string, args ...interface{})      {}
func (*Assertions) HTTPSuccess(args ...interface{})                      {}
func (*Assertions) HTTPSuccessf(msg string, args ...interface{})         {}
func (*Assertions) Implements(args ...interface{})                       {}
func (*Assertions) Implementsf(msg string, args ...interface{})          {}
func (*Assertions) InDelta(args ...interface{})                          {}
func (*Assertions) InDeltaf(msg string, args ...interface{})             {}
func (*Assertions) InDeltaMapValues(args ...interface{})                 {}
func (*Assertions) InDeltaMapValuesf(msg string, args ...interface{})    {}
func (*Assertions) InDeltaSlice(args ...interface{})                     {}
func (*Assertions) InDeltaSlicef(msg string, args ...interface{})        {}
func (*Assertions) InEpsilon(args ...interface{})                        {}
func (*Assertions) InEpsilonf(msg string, args ...interface{})           {}
func (*Assertions) InEpsilonSlice(args ...interface{})                   {}
func (*Assertions) InEpsilonSlicef(msg string, args ...interface{})      {}
func (*Assertions) IsDecreasing(args ...interface{})                     {}
func (*Assertions) IsDecreasingf(msg string, args ...interface{})        {}
func (*Assertions) IsIncreasing(args ...interface{})                     {}
func (*Assertions) IsIncreasingf(msg string, args ...interface{})        {}
func (*Assertions) IsNonDecreasing(args ...interface{})                  {}
func (*Assertions) IsNonDecreasingf(msg string, args ...interface{})     {}
func (*Assertions) IsNonIncreasing(args ...interface{})                  {}
func (*Assertions) IsNonIncreasingf(msg string, args ...interface{})     {}
func (*Assertions) IsNotType(args ...interface{})                        {}
func (*Assertions) IsNotTypef(msg string, args ...interface{})           {}
func (*Assertions) IsType(args ...interface{})                           {}
func (*Assertions) IsTypef(msg string, args ...interface{})              {}
func (*Assertions) JSONEq(args ...interface{})                           {}
func (*Assertions) JSONEqf(msg string, args ...interface{})              {}
func (*Assertions) Len(args ...interface{})                              {}
func (*Assertions) Lenf(msg string, args ...interface{})                 {}
func (*Assertions) Less(args ...interface{})                             {}
func (*Assertions) Lessf(msg string, args ...interface{})                {}
func (*Assertions) LessOrEqual(args ...interface{})                      {}
func (*Assertions) LessOrEqualf(msg string, args ...interface{})         {}
func (*Assertions) Negative(args ...interface{})                         {}
func (*Assertions) Negativef(msg string, args ...interface{})            {}
func (*Assertions) Never(args ...interface{})                            {}
func (*Assertions) Neverf(msg string, args ...interface{})               {}
func (*Assertions) Nil(args ...interface{})                              {}
func (*Assertions) Nilf(msg string, args ...interface{})                 {}
func (*Assertions) NoDirExists(args ...interface{})                      {}
func (*Assertions) NoDirExistsf(msg string, args ...interface{})         {}
func (*Assertions) NoError(args ...interface{})                          {}
func (*Assertions) NoErrorf(msg string, args ...interface{})             {}
func (*Assertions) NoFileExists(args ...interface{})                     {}
func (*Assertions) NoFileExistsf(msg string, args ...interface{})        {}
func (*Assertions) NotContains(args ...interface{})                      {}
func (*Assertions) NotContainsf(msg string, args ...interface{})         {}
func (*Assertions) NotElementsMatch(args ...interface{})                 {}
func (*Assertions) NotElementsMatchf(msg string, args ...interface{})    {}
func (*Assertions) NotEmpty(args ...interface{})                         {}
func (*Assertions) NotEmptyf(msg string, args ...interface{})            {}
func (*Assertions) NotEqual(args ...interface{})                         {}
func (*Assertions) NotEqualf(msg string, args ...interface{})            {}
func (*Assertions) NotEqualValues(args ...interface{})                   {}
func (*Assertions) NotEqualValuesf(msg string, args ...interface{})      {}
func (*Assertions) NotErrorAs(args ...interface{})                       {}
func (*Assertions) NotErrorAsf(msg string, args ...interface{})          {}
func (*Assertions) NotErrorIs(args ...interface{})                       {}
func (*Assertions) NotErrorIsf(msg string, args ...interface{})          {}
func (*Assertions) NotImplements(args ...interface{})                    {}
func (*Assertions) NotImplementsf(msg string, args ...interface{})       {}
func (*Assertions) NotNil(args ...interface{})                           {}
func (*Assertions) NotNilf(msg string, args ...interface{})              {}
func (*Assertions) NotPanics(args ...interface{})                        {}
func (*Assertions) NotPanicsf(msg string, args ...interface{})           {}
func (*Assertions) NotRegexp(args ...interface{})                        {}
func (*Assertions) NotRegexpf(msg string, args ...interface{})           {}
func (*Assertions) NotSame(args ...interface{})                          {}
func (*Assertions) NotSamef(msg string, args ...interface{})             {}
func (*Assertions) NotSubset(args ...interface{})                        {}
func (*Assertions) NotSubsetf(msg string, args ...interface{})           {}
func (*Assertions) NotZero(args ...interface{})                          {}
func (*Assertions) NotZerof(msg string, args ...interface{})             {}
func (*Assertions) Panics(args ...interface{})                           {}
func (*Assertions) Panicsf(msg string, args ...interface{})              {}
func (*Assertions) PanicsWithError(args ...interface{})                  {}
func (*Assertions) PanicsWithErrorf(msg string, args ...interface{})     {}
func (*Assertions) PanicsWithValue(args ...interface{})                  {}
func (*Assertions) PanicsWithValuef(msg string, args ...interface{})     {}
func (*Assertions) Positive(args ...interface{})                         {}
func (*Assertions) Positivef(msg string, args ...interface{})            {}
func (*Assertions) Regexp(args ...interface{})                           {}
func (*Assertions) Regexpf(msg string, args ...interface{})              {}
func (*Assertions) Same(args ...interface{})                             {}
func (*Assertions) Samef(msg string, args ...interface{})                {}
func (*Assertions) Subset(args ...interface{})                           {}
func (*Assertions) Subsetf(msg string, args ...interface{})              {}
func (*Assertions) True(args ...interface{})                             {}
func (*Assertions) Truef(msg string, args ...interface{})                {}
func (*Assertions) WithinDuration(args ...interface{})                   {}
func (*Assertions) WithinDurationf(msg string, args ...interface{})      {}
func (*Assertions) WithinRange(args ...interface{})                      {}
func (*Assertions) WithinRangef(msg string, args ...interface{})         {}
func (*Assertions) YAMLEq(args ...interface{})                           {}
func (*Assertions) YAMLEqf(msg string, args ...interface{})              {}
func (*Assertions) Zero(args ...interface{})                             {}
func (*Assertions) Zerof(msg string, args ...interface{})                {}
