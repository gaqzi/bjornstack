// Package analyzer reports a function that logs an error under the
// err attribute and also returns it.
//
// Rule: languages/go.md log-style (heading "Go style"): "Handle an
// error once: the unit that handles it logs it, and a unit that
// returns it does not also log it." With the convention that an error
// goes under an err attribute (also log-style), the logged error is
// findable, so logging it and returning it in one function is a
// binary check. Catalog row c-log-once, convention v-err-attr.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports a return of an error value, or of a %w wrap of it,
// in a function that also passed that value to a log/slog call under
// the "err" key.
var Analyzer = &analysis.Analyzer{
	Name: "errattr",
	Doc:  "reports an error logged under the err attribute and also returned (languages/go.md log-style)",
	Run:  run,
}

var slogFuncs = map[string]bool{
	"Debug": true, "Info": true, "Warn": true, "Error": true, "Log": true, "LogAttrs": true,
	"DebugContext": true, "InfoContext": true, "WarnContext": true, "ErrorContext": true,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch fn := n.(type) {
			case *ast.FuncDecl:
				if fn.Body != nil {
					checkFunc(pass, fn.Body)
				}
			case *ast.FuncLit:
				checkFunc(pass, fn.Body)
			}
			return true
		})
	}
	return nil, nil
}

// checkFunc looks at one function's own statements; a func literal
// inside it is its own function and is checked on its own.
func checkFunc(pass *analysis.Pass, body *ast.BlockStmt) {
	logged := map[types.Object]token.Pos{}
	var returns []*ast.ReturnStmt
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			if isSlogCall(pass, n) {
				for _, obj := range errAttrs(pass, n.Args) {
					if _, seen := logged[obj]; !seen {
						logged[obj] = n.Pos()
					}
				}
			}
		case *ast.ReturnStmt:
			returns = append(returns, n)
		}
		return true
	})
	if len(logged) == 0 {
		return
	}
	for _, ret := range returns {
		for _, result := range ret.Results {
			obj := returnedError(pass, result)
			if obj == nil {
				continue
			}
			if at, ok := logged[obj]; ok {
				pass.Reportf(result.Pos(), "%s is logged under the err attribute at line %d and also returned: handle it once, log it or return it (log-style)",
					obj.Name(), pass.Fset.Position(at).Line)
			}
		}
	}
}

// isSlogCall reports a call of a log/slog logging function or a
// *slog.Logger logging method.
func isSlogCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := callee(pass, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "log/slog" || !slogFuncs[fn.Name()] {
		return false
	}
	recv := fn.Signature().Recv()
	return recv == nil || types.TypeString(recv.Type(), nil) == "*log/slog.Logger"
}

// errAttrs returns the error variables passed under the "err" key:
// as a "err", v pair or as slog.Any("err", v).
func errAttrs(pass *analysis.Pass, args []ast.Expr) []types.Object {
	var objs []types.Object
	for i, arg := range args {
		if isErrKey(pass, arg) && i+1 < len(args) {
			if obj := errorVar(pass, args[i+1]); obj != nil {
				objs = append(objs, obj)
			}
			continue
		}
		if call, ok := ast.Unparen(arg).(*ast.CallExpr); ok && len(call.Args) == 2 {
			fn := callee(pass, call)
			if fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "log/slog" && fn.Name() == "Any" && isErrKey(pass, call.Args[0]) {
				if obj := errorVar(pass, call.Args[1]); obj != nil {
					objs = append(objs, obj)
				}
			}
		}
	}
	return objs
}

func isErrKey(pass *analysis.Pass, expr ast.Expr) bool {
	v := pass.TypesInfo.Types[expr].Value
	return v != nil && v.Kind() == constant.String && constant.StringVal(v) == "err"
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

// errorVar returns the variable expr names when its type is an error.
func errorVar(pass *analysis.Pass, expr ast.Expr) types.Object {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	obj, ok := pass.TypesInfo.Uses[id].(*types.Var)
	if !ok || !types.Implements(obj.Type(), errorType) {
		return nil
	}
	return obj
}

// returnedError returns the error variable a return result hands
// back: the variable itself, or the %w argument of fmt.Errorf.
func returnedError(pass *analysis.Pass, result ast.Expr) types.Object {
	if obj := errorVar(pass, result); obj != nil {
		return obj
	}
	call, ok := ast.Unparen(result).(*ast.CallExpr)
	if !ok || len(call.Args) < 2 {
		return nil
	}
	fn := callee(pass, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" || fn.Name() != "Errorf" {
		return nil
	}
	format := pass.TypesInfo.Types[call.Args[0]].Value
	if format == nil || format.Kind() != constant.String || !strings.Contains(constant.StringVal(format), "%w") {
		return nil
	}
	for _, arg := range call.Args[1:] {
		if obj := errorVar(pass, arg); obj != nil {
			return obj
		}
	}
	return nil
}

func callee(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	var id *ast.Ident
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
	default:
		return nil
	}
	fn, _ := pass.TypesInfo.Uses[id].(*types.Func)
	return fn
}
