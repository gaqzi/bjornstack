// Package analyzer reports a bare defer f.Close() on a file opened for
// writing.
//
// Rule: languages/go.md err-check (heading "Go pitfalls"). A bare
// defer f.Close() discards Close's error, which for a file that was
// written can be the only report that the write failed: use it only
// for a file that was only read.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"
	"os"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer reports defer x.Close() where x is a local variable assigned,
// in the same function, from os.Create, os.CreateTemp, or os.OpenFile
// with a constant flag that opens for writing.
var Analyzer = &analysis.Analyzer{
	Name: "deferclosewritten",
	Doc:  "reports a bare defer f.Close() on a file opened for writing in the same function (languages/go.md err-check)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				checkFunc(pass, fn.Body)
			}
		}
	}
	return nil, nil
}

func checkFunc(pass *analysis.Pass, body *ast.BlockStmt) {
	written := map[types.Object]string{}
	ast.Inspect(body, func(n ast.Node) bool {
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
		case *ast.DeferStmt:
			sel, ok := n.Call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Close" || len(n.Call.Args) != 0 {
				return true
			}
			if obj := identObj(pass, sel.X); obj != nil && written[obj] != "" {
				pass.Reportf(n.Pos(), "defer %s.Close() discards the error of closing a file opened with %s: close it on the success path and return the error (err-check)", obj.Name(), written[obj])
			}
		}
		return true
	})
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
