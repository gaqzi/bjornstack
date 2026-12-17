// Package analyzer reports control flow in Go test bodies.
//
// Rule: languages/go.md no-test-logic (heading "Unit tests and
// coordinators"); strategies/testing.md step 7 no-test-logic. A test
// body's only loop is the for over a table's cases that calls t.Run;
// its if, switch and select move into assertion functions and helpers.
package analyzer

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports if, switch, type switch and select statements, and
// loops that do not call Run, in TestXxx and FuzzXxx bodies and in the
// func literals they pass to t.Run.
var Analyzer = &analysis.Analyzer{
	Name: "notestlogic",
	Doc:  "reports control flow in test bodies (languages/go.md no-test-logic)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Recv != nil || !isTestBody(pass, fn) {
				continue
			}
			checkBody(pass, fn.Body)
		}
	}
	return nil, nil
}

// isTestBody reports whether fn is a TestXxx(*testing.T) or
// FuzzXxx(*testing.F) function. TestMain and benchmarks are left alone.
func isTestBody(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	params := fn.Type.Params.List
	if len(params) != 1 || len(params[0].Names) > 1 {
		return false
	}
	typ := pass.TypesInfo.TypeOf(params[0].Type)
	switch {
	case hasPrefixName(fn.Name.Name, "Test"):
		return isTestingPtr(typ, "T")
	case hasPrefixName(fn.Name.Name, "Fuzz"):
		return isTestingPtr(typ, "F")
	}
	return false
}

// hasPrefixName applies go test's rule: the prefix, then nothing or a
// character that is not a lower-case letter.
func hasPrefixName(name, prefix string) bool {
	if !strings.HasPrefix(name, prefix) {
		return false
	}
	rest := name[len(prefix):]
	return rest == "" || !(rest[0] >= 'a' && rest[0] <= 'z')
}

func isTestingPtr(typ types.Type, name string) bool {
	ptr, ok := typ.(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "testing" && obj.Name() == name
}

// checkBody walks a test body. It descends into a func literal only when
// that literal is a subtest passed to t.Run; any other func literal is
// an assertion function, a double or a helper, which may hold logic.
func checkBody(pass *analysis.Pass, body *ast.BlockStmt) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if sub := subtest(pass, n); sub != nil {
				checkBody(pass, sub.Body)
			}
		case *ast.IfStmt:
			pass.Reportf(n.Pos(), "if in a test body: move it into an assertion function (no-test-logic)")
		case *ast.SwitchStmt:
			pass.Reportf(n.Pos(), "switch in a test body: move it into an assertion function (no-test-logic)")
		case *ast.TypeSwitchStmt:
			pass.Reportf(n.Pos(), "type switch in a test body: move it into an assertion function (no-test-logic)")
		case *ast.SelectStmt:
			pass.Reportf(n.Pos(), "select in a test body: move it into a helper such as receiveOne(t, ch) (no-test-logic)")
		case *ast.ForStmt:
			if !callsRun(pass, n.Body) {
				pass.Reportf(n.Pos(), "loop in a test body that does not call t.Run: only the table loop may loop (no-test-logic)")
			}
		case *ast.RangeStmt:
			if !callsRun(pass, n.Body) {
				pass.Reportf(n.Pos(), "loop in a test body that does not call t.Run: only the table loop may loop (no-test-logic)")
			}
		}
		return true
	})
}

// subtest returns the func literal of a t.Run(name, func(t *testing.T))
// call, or nil.
func subtest(pass *analysis.Pass, call *ast.CallExpr) *ast.FuncLit {
	if !isRunCall(pass, call) || len(call.Args) != 2 {
		return nil
	}
	lit, _ := call.Args[1].(*ast.FuncLit)
	return lit
}

// isRunCall reports whether call is Run on a *testing.T, or Add on a
// *testing.F (a fuzz test's seed loop).
func isRunCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	typ := pass.TypesInfo.TypeOf(sel.X)
	switch sel.Sel.Name {
	case "Run":
		return isTestingPtr(typ, "T")
	case "Add":
		return isTestingPtr(typ, "F")
	}
	return false
}

// callsRun reports whether a loop body calls t.Run or f.Add directly,
// outside any func literal.
func callsRun(pass *analysis.Pass, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if isRunCall(pass, n) {
				found = true
			}
		}
		return !found
	})
	return found
}
