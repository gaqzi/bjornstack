//go:build ruleguard

// Package gorules holds the ruleguard rule gocritic loads through
// .golangci.yml. The build tag keeps the file out of `go build ./...`
// and out of golangci-lint's own type check of the module.
package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

// suiteAssertMethods are the methods suite.Suite promotes from its
// embedded *assert.Assertions (testify v1.12.1 assertion_forward.go),
// each with an optional f suffix for the formatted form.
const suiteAssertMethods = `^(Condition|Contains|DirExists|ElementsMatch|Empty|Equal|EqualError|EqualExportedValues|EqualValues|Error|ErrorAs|ErrorContains|ErrorIs|Eventually|EventuallyWithT|Exactly|Fail|FailNow|False|FileExists|Greater|GreaterOrEqual|HTTPBodyContains|HTTPBodyNotContains|HTTPError|HTTPRedirect|HTTPStatusCode|HTTPSuccess|Implements|InDelta|InDeltaMapValues|InDeltaSlice|InEpsilon|InEpsilonSlice|IsDecreasing|IsIncreasing|IsNonDecreasing|IsNonIncreasing|IsNotType|IsType|JSONEq|Len|Less|LessOrEqual|Negative|Never|Nil|NoDirExists|NoError|NoFileExists|NotContains|NotElementsMatch|NotEmpty|NotEqual|NotEqualValues|NotErrorAs|NotErrorIs|NotImplements|NotNil|NotPanics|NotRegexp|NotSame|NotSubset|NotZero|Panics|PanicsWithError|PanicsWithValue|Positive|Regexp|Same|Subset|True|WithinDuration|WithinRange|YAMLEq|Zero)f?$`

// bbSuiteRequire enforces b-bb-suite-require: a testify suite asserts
// through s.Require(), since s.Equal and s.Assert().Equal behave like
// assert and let the test run on (languages/go.md bb-infra).
func bbSuiteRequire(m dsl.Matcher) {
	m.Import("github.com/stretchr/testify/suite")

	m.Match(`$s.Assert().$m($*_)`).
		Where(m["s"].Type.Implements("suite.TestingSuite")).
		Report(`b-bb-suite-require: assert through $s.Require().$m, not $s.Assert() (go.md bb-infra)`)

	m.Match(`$s.$m($*_)`).
		Where(m["s"].Type.Implements("suite.TestingSuite") &&
			m["m"].Text.Matches(suiteAssertMethods)).
		Report(`b-bb-suite-require: assert through $s.Require().$m, since $s.$m behaves like assert (go.md bb-infra)`)
}
