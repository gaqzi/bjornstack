// Package bbsuiterequire reports testify suite assertions that do not
// go through s.Require() (b-bb-suite-require). It replaces the ruleguard
// rules that gocritic ran: the rule id and report texts are the same.
package bbsuiterequire

import (
	"go/ast"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports s.Assert().X and the assert methods a testify suite
// promotes, called on a type that implements suite.TestingSuite.
var Analyzer = &analysis.Analyzer{
	Name:     "bbsuiterequire",
	Doc:      "reports testify suite assertions that bypass s.Require()",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

const suitePath = "github.com/stretchr/testify/suite"

// suiteAssertMethods are the methods suite.Suite promotes from its
// embedded *assert.Assertions (testify v1.12.1 assertion_forward.go),
// each with an optional f suffix for the formatted form.
var suiteAssertMethods = regexp.MustCompile(`^(Condition|Contains|DirExists|ElementsMatch|Empty|Equal|EqualError|EqualExportedValues|EqualValues|Error|ErrorAs|ErrorContains|ErrorIs|Eventually|EventuallyWithT|Exactly|Fail|FailNow|False|FileExists|Greater|GreaterOrEqual|HTTPBodyContains|HTTPBodyNotContains|HTTPError|HTTPRedirect|HTTPStatusCode|HTTPSuccess|Implements|InDelta|InDeltaMapValues|InDeltaSlice|InEpsilon|InEpsilonSlice|IsDecreasing|IsIncreasing|IsNonDecreasing|IsNonIncreasing|IsNotType|IsType|JSONEq|Len|Less|LessOrEqual|Negative|Never|Nil|NoDirExists|NoError|NoFileExists|NotContains|NotElementsMatch|NotEmpty|NotEqual|NotEqualValues|NotErrorAs|NotErrorIs|NotImplements|NotNil|NotPanics|NotRegexp|NotSame|NotSubset|NotZero|Panics|PanicsWithError|PanicsWithValue|Positive|Regexp|Same|Subset|True|WithinDuration|WithinRange|YAMLEq|Zero)f?$`)

func run(pass *analysis.Pass) (any, error) {
	suiteIface := testingSuite(pass.Pkg)
	if suiteIface == nil {
		return nil, nil
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return
		}
		if checkAssertCall(pass, suiteIface, call, sel) {
			return
		}
		if implements(pass, sel.X, suiteIface) && suiteAssertMethods.MatchString(sel.Sel.Name) {
			recv := types.ExprString(sel.X)
			pass.Reportf(call.Pos(), "b-bb-suite-require: assert through %s.Require().%s, since %s.%s behaves like assert (go.md bb-infra)",
				recv, sel.Sel.Name, recv, sel.Sel.Name)
		}
	})
	return nil, nil
}

// checkAssertCall reports call, of the form $s.Assert().$m(...), when $s
// is a suite, and says whether call has that form.
func checkAssertCall(pass *analysis.Pass, suiteIface *types.Interface, call *ast.CallExpr, sel *ast.SelectorExpr) bool {
	inner, ok := sel.X.(*ast.CallExpr)
	if !ok || len(inner.Args) != 0 {
		return false
	}
	assertSel, ok := inner.Fun.(*ast.SelectorExpr)
	if !ok || assertSel.Sel.Name != "Assert" {
		return false
	}
	if !implements(pass, assertSel.X, suiteIface) {
		return false
	}
	recv := types.ExprString(assertSel.X)
	pass.Reportf(call.Pos(), "b-bb-suite-require: assert through %s.Require().%s, not %s.Assert() (go.md bb-infra)",
		recv, sel.Sel.Name, recv)
	return true
}

// testingSuite finds suite.TestingSuite among the packages pkg imports,
// or returns nil when pkg does not import testify's suite package.
func testingSuite(pkg *types.Package) *types.Interface {
	for _, imp := range pkg.Imports() {
		if imp.Path() != suitePath {
			continue
		}
		obj := imp.Scope().Lookup("TestingSuite")
		if obj == nil {
			return nil
		}
		iface, _ := obj.Type().Underlying().(*types.Interface)
		return iface
	}
	return nil
}

// implements reports whether the type of expr implements iface, as is:
// only a pointer receiver has the suite's pointer methods. An expression with
// no type, such as a package name like require, is not a suite;
// types.Implements also returns false for the invalid type.
func implements(pass *analysis.Pass, expr ast.Expr, iface *types.Interface) bool {
	t := pass.TypesInfo.TypeOf(expr)
	if t == nil {
		return false
	}
	return types.Implements(t, iface)
}
