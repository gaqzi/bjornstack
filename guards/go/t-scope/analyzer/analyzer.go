// Package analyzer reports a *testing.T used outside the scope it
// belongs to.
//
// Rules, both in languages/go.md under "Go pitfalls": testify-traps,
// inside t.Run assert with the subtest's t, because an assertion built
// from the parent's t reports a subtest's failure against the parent
// and the failing subtest prints PASS; and t-context-cleanup,
// t.Context() is cancelled before the test's t.Cleanup functions run,
// so cleanup that needs a context uses context.WithoutCancel(ctx).
package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	assertPkg  = "github.com/stretchr/testify/assert"
	requirePkg = "github.com/stretchr/testify/require"
)

// Analyzer reports a parent test's t, or an assertion object built from
// it, used inside a t.Run callback; and t.Context(), or a ctx taken
// from it, used inside a t.Cleanup function.
var Analyzer = &analysis.Analyzer{
	Name: "tscope",
	Doc:  "reports a parent t used in a subtest and t.Context() used in cleanup (languages/go.md testify-traps, t-context-cleanup)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ctxVars := testContextVars(pass, file)
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			lit, ok := call.Args[len(call.Args)-1].(*ast.FuncLit)
			if !ok {
				return true
			}
			switch testingMethod(pass, call) {
			case "Run":
				checkSubtest(pass, lit)
			case "Cleanup":
				checkCleanup(pass, lit, ctxVars)
			}
			return true
		})
	}
	return nil, nil
}

// testingMethod returns the name of the testing package method call
// invokes, or "".
func testingMethod(pass *analysis.Pass, call *ast.CallExpr) string {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "testing" || fn.Type().(*types.Signature).Recv() == nil {
		return ""
	}
	return fn.Name()
}

// checkSubtest reports, inside a t.Run callback, a *testing.T or a
// testify Assertions value declared outside the callback and used to
// report. Nested t.Run callbacks are skipped here; each is checked on
// its own, against what is declared outside it.
func checkSubtest(pass *analysis.Pass, lit *ast.FuncLit) {
	outside := func(e ast.Expr) (*types.Var, bool) {
		id, ok := ast.Unparen(e).(*ast.Ident)
		if !ok {
			return nil, false
		}
		v, ok := pass.TypesInfo.Uses[id].(*types.Var)
		if !ok || within(v.Pos(), lit) {
			return nil, false
		}
		return v, true
	}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if isSubtestCall(pass, call) {
			return false
		}
		fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
		if !ok || fn.Pkg() == nil {
			return true
		}
		sig := fn.Type().(*types.Signature)
		pkg := fn.Pkg().Path()
		switch {
		case sig.Recv() == nil && (pkg == assertPkg || pkg == requirePkg) && len(call.Args) > 0:
			if v, ok := outside(call.Args[0]); ok && isTestingT(v.Type()) {
				pass.Reportf(call.Args[0].Pos(), "%s inside t.Run uses the parent's %s: a failure is reported against the parent (testify-traps)", qualified(fn), v.Name())
			}
		case sig.Recv() != nil && (pkg == assertPkg || pkg == requirePkg) && isAssertions(sig.Recv().Type()):
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				if v, ok := outside(sel.X); ok {
					pass.Reportf(sel.X.Pos(), "%s.%s inside t.Run uses assertions built from the parent's t: a failure is reported against the parent (testify-traps)", v.Name(), fn.Name())
				}
			}
		case sig.Recv() != nil && pkg == "testing" && reports(fn.Name()):
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				if v, ok := outside(sel.X); ok && isTestingT(v.Type()) {
					pass.Reportf(sel.X.Pos(), "%s.%s inside t.Run uses the parent's t: a failure is reported against the parent (testify-traps)", v.Name(), fn.Name())
				}
			}
		}
		return true
	})
}

// isSubtestCall reports a t.Run call with a func literal callback.
func isSubtestCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	if len(call.Args) == 0 {
		return false
	}
	_, ok := call.Args[len(call.Args)-1].(*ast.FuncLit)
	return ok && testingMethod(pass, call) == "Run"
}

func reports(name string) bool {
	switch name {
	case "Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow":
		return true
	}
	return false
}

// checkCleanup reports t.Context(), and a ctx variable assigned from
// it, used in a cleanup function, unless wrapped in
// context.WithoutCancel.
func checkCleanup(pass *analysis.Pass, lit *ast.FuncLit, ctxVars map[types.Object]bool) {
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			if isWithoutCancel(pass, n) {
				return false
			}
			if testingMethod(pass, n) == "Context" {
				pass.Reportf(n.Pos(), "t.Context() in cleanup is already cancelled: use context.WithoutCancel (t-context-cleanup)")
				return false
			}
		case *ast.Ident:
			if obj := pass.TypesInfo.Uses[n]; obj != nil && ctxVars[obj] {
				pass.Reportf(n.Pos(), "%s comes from t.Context(), which is cancelled before cleanup runs: use context.WithoutCancel(%s) (t-context-cleanup)", n.Name, n.Name)
			}
		}
		return true
	})
}

// testContextVars finds variables defined as name := t.Context().
func testContextVars(pass *analysis.Pass, file *ast.File) map[types.Object]bool {
	vars := map[types.Object]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != len(assign.Rhs) {
			return true
		}
		for i, rhs := range assign.Rhs {
			call, ok := rhs.(*ast.CallExpr)
			if !ok || testingMethod(pass, call) != "Context" {
				continue
			}
			if id, ok := assign.Lhs[i].(*ast.Ident); ok {
				if obj := pass.TypesInfo.ObjectOf(id); obj != nil {
					vars[obj] = true
				}
			}
		}
		return true
	})
	return vars
}

func isWithoutCancel(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == "context" && fn.Name() == "WithoutCancel"
}

func within(pos token.Pos, node ast.Node) bool {
	return node.Pos() <= pos && pos < node.End()
}

func isTestingT(typ types.Type) bool {
	return isPtrTo(typ, "testing", "T")
}

func isAssertions(typ types.Type) bool {
	return isPtrTo(typ, assertPkg, "Assertions") || isPtrTo(typ, requirePkg, "Assertions")
}

func isPtrTo(typ types.Type, pkg, name string) bool {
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

func qualified(fn *types.Func) string {
	return fn.Pkg().Name() + "." + fn.Name()
}
