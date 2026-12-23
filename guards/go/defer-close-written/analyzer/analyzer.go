// Package analyzer reports a discarded Close on a file opened for
// writing.
//
// Rule: languages/go.md err-check (heading "Go pitfalls"). A Close
// whose error is dropped, as in defer f.Close(), f.Close() or
// _ = f.Close(), hides what can be the only report that a write
// failed: close a written file on the success path and return the
// error. A file that was only read may discard it.
//
// One discard passes: _ = f.Close() as a direct statement of an
// if <error variable> != nil body, outside any deferred func literal,
// when the same function uses the error of an f.Close() after that if
// and outside every such branch. The body must end in a return, every
// return in it (func literals aside) must return an error that is not
// the literal nil, and no break, continue or goto may leave it. The
// function is already returning a failure there, and the success path
// still checks Close.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"
	"os"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer reports a discarded x.Close() where x is a local variable
// assigned, in the same function, from os.Create, os.CreateTemp, or
// os.OpenFile with a constant flag that opens for writing. The discard
// is a bare defer x.Close(), a bare x.Close() statement, or
// _ = x.Close(), also inside a function literal. _ = x.Close() passes
// in a branch that returns an earlier error, as the package comment
// says.
var Analyzer = &analysis.Analyzer{
	Name: "deferclosewritten",
	Doc:  "reports a discarded Close on a file opened for writing in the same function: defer f.Close(), f.Close() or _ = f.Close() (languages/go.md err-check)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				checkFunc(pass, fn)
			}
		}
	}
	return nil, nil
}

func checkFunc(pass *analysis.Pass, decl *ast.FuncDecl) {
	passing := passingDiscards(pass, decl)
	written := map[types.Object]string{}
	report := func(stmt ast.Node, prefix string, call *ast.CallExpr) {
		obj := closedObj(pass, call)
		if obj == nil || written[obj] == "" {
			return
		}
		pass.Reportf(stmt.Pos(), "%s%s discards the error of closing a file opened with %s: close it on the success path and return the error (err-check)", prefix, closeText(call), written[obj])
	}
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			if len(n.Rhs) != 1 || len(n.Lhs) == 0 {
				return true
			}
			if opener := writeOpener(pass, n.Rhs[0]); opener != "" {
				if obj := identObj(pass, n.Lhs[0]); obj != nil {
					written[obj] = opener
				}
			}
			if call, ok := blankCall(n); ok && !passing[n] {
				report(n, "_ = ", call)
			}
		case *ast.DeferStmt:
			report(n, "defer ", n.Call)
		case *ast.ExprStmt:
			if call, ok := n.X.(*ast.CallExpr); ok {
				report(n, "", call)
			}
		}
		return true
	})
}

// closedObj returns the variable x of a call x.Close() with no
// arguments, or nil for any other call.
func closedObj(pass *analysis.Pass, call *ast.CallExpr) types.Object {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Close" || len(call.Args) != 0 {
		return nil
	}
	return identObj(pass, sel.X)
}

// closeText spells a call x.Close() as it reads in a statement. It is
// only used for a call closedObj has accepted.
func closeText(call *ast.CallExpr) string {
	return types.ExprString(call.Fun) + "()"
}

func isBlank(expr ast.Expr) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == "_"
}

// blankCall returns the call of a statement _ = call.
func blankCall(assign *ast.AssignStmt) (*ast.CallExpr, bool) {
	if len(assign.Lhs) != 1 || len(assign.Rhs) != 1 || !isBlank(assign.Lhs[0]) {
		return nil, false
	}
	call, ok := assign.Rhs[0].(*ast.CallExpr)
	return call, ok
}

// writeOpener names the os call that opens a file for writing, or
// returns "" for any other expression.
func writeOpener(pass *analysis.Pass, expr ast.Expr) string {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return ""
	}
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "os" {
		return ""
	}
	switch fn.Name() {
	case "Create", "CreateTemp":
		return "os." + fn.Name()
	case "OpenFile":
		if len(call.Args) == 3 && opensForWrite(pass, call.Args[1]) {
			return "os.OpenFile"
		}
	}
	return ""
}

// opensForWrite reports a constant flag with O_WRONLY or O_RDWR set. A
// flag computed at run time is not judged.
func opensForWrite(pass *analysis.Pass, flag ast.Expr) bool {
	value := pass.TypesInfo.Types[flag].Value
	if value == nil {
		return false
	}
	n, exact := constant.Int64Val(constant.ToInt(value))
	return exact && n&int64(os.O_WRONLY|os.O_RDWR) != 0
}

func identObj(pass *analysis.Pass, expr ast.Expr) types.Object {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	if obj, ok := pass.TypesInfo.ObjectOf(id).(*types.Var); ok {
		return obj
	}
	return nil
}
