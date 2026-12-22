// Package errwrap reports error-wrapping, error-text and test-time rule
// violations. It replaces the ruleguard rules that gocritic ran: the
// rule ids and report texts are the same.
package errwrap

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports the error-wrapping, error-text and test-time rule
// violations: b-errorf-one-w, b-errorf-w-position, b-errmsg-no-failed-to,
// b-err-text-compare and b-test-time-utc.
var Analyzer = &analysis.Analyzer{
	Name:     "errwrap",
	Doc:      "reports error-wrapping, error-text and test-time rule violations",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	twoWraps = regexp.MustCompile(`%w.*%w`)
	wAtEnd   = regexp.MustCompile("%w[\"`]$")
	failedTo = regexp.MustCompile(`(?i)\b(failed to|couldn't|could not|unable to)\b`)
)

const testifyPath = "github.com/stretchr/testify/"

func run(pass *analysis.Pass) (any, error) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	inTest := inTestScope(pass)

	var failure error
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CallExpr:
			if err := checkCall(pass, n, inTest(n.Pos())); err != nil && failure == nil {
				failure = err
			}
		case *ast.BinaryExpr:
			if inTest(n.Pos()) && (n.Op == token.EQL || n.Op == token.NEQ) {
				reportLocal(pass, n.X)
				reportLocal(pass, n.Y)
			}
		}
	})
	return nil, failure
}

// inTestScope returns a func telling whether a position lies in a test
// file or in a package whose path ends in /testsetup/a.
func inTestScope(pass *analysis.Pass) func(token.Pos) bool {
	testA := strings.HasSuffix(pass.Pkg.Path(), "/testsetup/a")
	return func(pos token.Pos) bool {
		return testA || strings.HasSuffix(pass.Fset.File(pos).Name(), "_test.go")
	}
}

func checkCall(pass *analysis.Pass, call *ast.CallExpr, inTest bool) error {
	switch {
	case isFunc(pass, call.Fun, "fmt", "Errorf") && len(call.Args) > 0:
		reported, err := checkErrorf(pass, call)
		if err != nil || reported {
			return err
		}
		return checkNoFailedTo(pass, call.Args[0])
	case isFunc(pass, call.Fun, "errors", "New") && len(call.Args) == 1:
		return checkNoFailedTo(pass, call.Args[0])
	case isTestifyEqual(pass, call.Fun) && len(call.Args) >= 3:
		checkTextCompare(pass, call)
	case inTest && isFunc(pass, call.Fun, "time", "Date") && len(call.Args) == 8:
		checkTimeDate(pass, call.Args[7])
	case inTest && isMethod(pass, call.Fun, "time", "In") && len(call.Args) == 1:
		reportLocal(pass, call.Args[0])
	case inTest && isFunc(pass, call.Fun, "time", "ParseInLocation") && len(call.Args) == 3:
		reportLocal(pass, call.Args[2])
	}
	return nil
}

// checkErrorf applies the %w rules to a constant format, judged on the
// source text of the format expression as the ruleguard rules did. It
// reports at most one rule and says whether it did.
func checkErrorf(pass *analysis.Pass, call *ast.CallExpr) (reported bool, err error) {
	text, ok, err := constantSource(pass, call.Args[0])
	if err != nil || !ok {
		return false, err
	}
	if twoWraps.MatchString(text) {
		pass.Reportf(call.Pos(), "b-errorf-one-w: more than one %%w in fmt.Errorf; wrap one cause, format the rest with %%v (go.md err-wrap-verb)")
		return true, nil
	}
	if strings.Contains(text, "%w") && !wAtEnd.MatchString(text) && !strings.HasPrefix(text, `"%w`) {
		pass.Reportf(call.Pos(), "b-errorf-w-position: %%w goes at the end of the format, or first for a category sentinel (go.md err-wrap-where)")
		return true, nil
	}
	return false, nil
}

func checkNoFailedTo(pass *analysis.Pass, format ast.Expr) error {
	text, ok, err := constantSource(pass, format)
	if err != nil || !ok {
		return err
	}
	if failedTo.MatchString(text) {
		pass.Reportf(format.Pos(), `b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)`)
	}
	return nil
}

// checkTextCompare reports an equality assertion whose expected or actual
// argument is err.Error() of a value implementing error.
func checkTextCompare(pass *analysis.Pass, call *ast.CallExpr) {
	for _, arg := range call.Args[1:3] {
		if isErrorText(pass, arg) {
			pass.Reportf(call.Pos(), "b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error() (go.md err-test-identity)")
			return
		}
	}
}

func checkTimeDate(pass *analysis.Pass, loc ast.Expr) {
	if reportLocal(pass, loc) {
		return
	}
	if sel, ok := loc.(*ast.SelectorExpr); ok && isTimeObject(pass, sel, "UTC") {
		return
	}
	pass.Reportf(loc.Pos(), "b-test-time-utc: build test times with time.Date(..., time.UTC), not %s (go.md test-time)", types.ExprString(loc))
}

// reportLocal reports e when it is written time.Local, and says whether
// it did.
func reportLocal(pass *analysis.Pass, e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || !isTimeObject(pass, sel, "Local") {
		return false
	}
	pass.Reportf(sel.Pos(), "b-test-time-utc: build test times in time.UTC or from the injected clock, not time.Local (go.md test-time)")
	return true
}

// constantSource returns the source text of e, and whether the type
// checker gives e a constant value (a literal, a named constant or a
// concatenation of constants).
func constantSource(pass *analysis.Pass, e ast.Expr) (text string, constant bool, err error) {
	if pass.TypesInfo.Types[e].Value == nil {
		return "", false, nil
	}
	start := pass.Fset.Position(e.Pos())
	end := pass.Fset.Position(e.End())
	src, err := pass.ReadFile(start.Filename)
	if err != nil {
		return "", false, fmt.Errorf("read source of %s: %w", start, err)
	}
	return string(src[start.Offset:end.Offset]), true, nil
}

// isFunc reports whether fun names the package-level function pkg.name.
func isFunc(pass *analysis.Pass, fun ast.Expr, pkg, name string) bool {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == pkg && fn.Name() == name
}

// isMethod reports whether fun is a selector naming the method name of a
// type declared in package pkg.
func isMethod(pass *analysis.Pass, fun ast.Expr, pkg, name string) bool {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == pkg && fn.Name() == name &&
		fn.Type().(*types.Signature).Recv() != nil
}

// isTestifyEqual reports whether fun is require.Equal or assert.Equal.
func isTestifyEqual(pass *analysis.Pass, fun ast.Expr) bool {
	return isFunc(pass, fun, testifyPath+"require", "Equal") ||
		isFunc(pass, fun, testifyPath+"assert", "Equal")
}

// isTimeObject reports whether sel is the package-level variable time.name.
func isTimeObject(pass *analysis.Pass, sel *ast.SelectorExpr, name string) bool {
	v, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Var)
	return ok && v.Pkg() != nil && v.Pkg().Path() == "time" && v.Name() == name
}

// isErrorText reports whether e is x.Error() where x implements error.
func isErrorText(pass *analysis.Pass, e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Error" {
		return false
	}
	errorType := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	return types.Implements(pass.TypesInfo.TypeOf(sel.X), errorType)
}
