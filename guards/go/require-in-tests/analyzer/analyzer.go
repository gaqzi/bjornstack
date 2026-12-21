// Package analyzer reports testify's assert in test code and stopping
// assertions in test doubles.
//
// Rules: languages/go.md test-require (heading "Tooling"): assert with
// require, and use assert only when deliberately collecting
// independent failures; languages/go.md coord-doubles (heading "Unit
// tests and coordinators") and testify-traps (heading "Go pitfalls"):
// a double reports with assert or t.Errorf, never require or t.Fatal,
// since the code may call it on another goroutine.
package analyzer

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	assertPkg  = "github.com/stretchr/testify/assert"
	requirePkg = "github.com/stretchr/testify/require"
)

// Analyzer reports, in _test.go files, assert calls in test code and
// require, t.Fatal and t.FailNow calls in test doubles.
var Analyzer = &analysis.Analyzer{
	Name: "requireintests",
	Doc:  "reports assert in test code and require or t.Fatal in test doubles (languages/go.md test-require, coord-doubles)",
	Run:  run,
}

// scope says whose code a function body is.
type scope int

const (
	// testCode is a function that takes a *testing.T, B or F: a test, a
	// subtest, an assertion function or a helper; or a func literal
	// passed straight to testing's Cleanup. It asserts with require.
	testCode scope = iota
	// doubleCode is a func literal inside test code that takes no
	// *testing.T, or a method of a type in a test file: the code under
	// test may call it on another goroutine, so it must not stop the
	// test.
	doubleCode
)

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if s, ok := declScope(pass, fn); ok {
				check(pass, fn.Body, s)
			}
		}
	}
	return nil, nil
}

// declScope classifies a declared function. A method on a type with a
// T() method is a testify suite method, which is test code reached
// through s.T(); it is left alone, as are functions with no testing
// parameter that are not methods (TestMain takes *testing.M).
func declScope(pass *analysis.Pass, fn *ast.FuncDecl) (scope, bool) {
	if takesTesting(pass, fn.Type) {
		return testCode, true
	}
	if fn.Recv == nil || hasTMethod(pass.TypesInfo.TypeOf(fn.Recv.List[0].Type)) {
		return 0, false
	}
	return doubleCode, true
}

func check(pass *analysis.Pass, body *ast.BlockStmt, s scope) {
	cleanups := map[*ast.FuncLit]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			inner := doubleCode
			if cleanups[n] || takesTesting(pass, n.Type) {
				inner = testCode
			}
			check(pass, n.Body, inner)
			return false
		case *ast.CallExpr:
			markCleanupFuncs(pass, n, cleanups)
			report(pass, n, s)
		}
		return true
	})
}

// markCleanupFuncs records the func literals written directly as
// arguments of a testing Cleanup call: they run on the test's own
// goroutine when it ends, so they are test code even though they take
// no *testing.T. Cleanup on other types, such as a pool, is not
// testing's.
func markCleanupFuncs(pass *analysis.Pass, call *ast.CallExpr, cleanups map[*ast.FuncLit]bool) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Name() != "Cleanup" || fn.Pkg() == nil || fn.Pkg().Path() != "testing" {
		return
	}
	for _, arg := range call.Args {
		if lit, ok := arg.(*ast.FuncLit); ok {
			cleanups[lit] = true
		}
	}
}

func report(pass *analysis.Pass, call *ast.CallExpr, s scope) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return
	}
	switch {
	case s == testCode && fn.Pkg().Path() == assertPkg && isAssertion(fn):
		pass.Reportf(call.Pos(), "assert.%s in test code: use require, or //nolint with the reason the failures are collected (test-require)", fn.Name())
	case s == doubleCode && stopsTest(fn) && !onCollectT(pass, call):
		pass.Reportf(call.Pos(), "%s outside the test's own code (a double, goroutine or Eventually condition): report with assert or t.Errorf (coord-doubles)", calleeName(fn))
	}
}

// isAssertion leaves out assert.New and the CollectT type's methods,
// which build or belong to the collecting machinery.
func isAssertion(fn *types.Func) bool {
	if fn.Name() == "New" {
		return false
	}
	recv := fn.Type().(*types.Signature).Recv()
	return recv == nil || !isNamed(recv.Type(), assertPkg, "CollectT")
}

// stopsTest reports require's assertions and testing's Fatal, Fatalf
// and FailNow, which end the goroutine they run on.
func stopsTest(fn *types.Func) bool {
	switch fn.Pkg().Path() {
	case requirePkg:
		return fn.Name() != "New"
	case "testing":
		switch fn.Name() {
		case "Fatal", "Fatalf", "FailNow":
			return true
		}
	}
	return false
}

// onCollectT accepts a require call whose first argument is an
// *assert.CollectT: inside EventuallyWithT, stopping the collecting
// goroutine is how testify means it to be used.
func onCollectT(pass *analysis.Pass, call *ast.CallExpr) bool {
	if len(call.Args) == 0 {
		return false
	}
	return isNamed(pass.TypesInfo.TypeOf(call.Args[0]), assertPkg, "CollectT")
}

func calleeName(fn *types.Func) string {
	if fn.Pkg().Path() == requirePkg {
		return "require." + fn.Name()
	}
	return "t." + fn.Name()
}

func takesTesting(pass *analysis.Pass, ft *ast.FuncType) bool {
	for _, field := range ft.Params.List {
		typ := pass.TypesInfo.TypeOf(field.Type)
		if isNamed(typ, "testing", "T") || isNamed(typ, "testing", "B") || isNamed(typ, "testing", "F") {
			return true
		}
	}
	return false
}

// isNamed reports whether typ is *pkg.name.
func isNamed(typ types.Type, pkg, name string) bool {
	ptr, ok := typ.(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == pkg && obj.Name() == name
}

// hasTMethod reports whether typ has a T() method, as a testify suite
// does.
func hasTMethod(typ types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(typ, true, nil, "T")
	_, ok := obj.(*types.Func)
	return ok
}
