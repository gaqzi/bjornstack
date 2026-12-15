// Package analyzer reports two ways a pointer to an error type misleads
// a caller.
//
// Rules: languages/go.md err-is-fresh-pointer (heading "Go pitfalls"):
// errors.Is(err, &T{}) compares pointers and matches only if T defines
// an Is method, so check a typed failure with errors.As; and
// languages/go.md err-identity (heading "Errors"): a function returns
// an error identity as error, never as *NotFoundError, because a nil
// pointer of that type stored in an error is not nil.
package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer reports errors.Is (and testify's ErrorIs) with a fresh
// pointer target whose type has no Is method, and exported functions
// that return a pointer to an error type.
var Analyzer = &analysis.Analyzer{
	Name: "errpointer",
	Doc:  "reports errors.Is with a fresh pointer target and functions returning *XxxError (languages/go.md err-is-fresh-pointer, err-identity)",
	Run:  run,
}

// isTargets maps a function to the index of its target argument.
var isTargets = map[string]int{
	"errors.Is": 1,
	"github.com/stretchr/testify/require.ErrorIs":    2,
	"github.com/stretchr/testify/assert.ErrorIs":     2,
	"github.com/stretchr/testify/require.NotErrorIs": 2,
	"github.com/stretchr/testify/assert.NotErrorIs":  2,
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				checkIsCall(pass, n)
			case *ast.FuncDecl:
				checkResults(pass, n)
			}
			return true
		})
	}
	return nil, nil
}

func checkIsCall(pass *analysis.Pass, call *ast.CallExpr) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Type().(*types.Signature).Recv() != nil {
		return
	}
	i, ok := isTargets[fn.Pkg().Path()+"."+fn.Name()]
	if !ok || len(call.Args) <= i || !isFreshPointer(pass, call.Args[i]) {
		return
	}
	typ := pass.TypesInfo.TypeOf(call.Args[i])
	if hasIsMethod(typ) {
		return
	}
	pass.Reportf(call.Args[i].Pos(), "%s with a fresh %s never matches: %s has no Is method; use errors.As (err-is-fresh-pointer)",
		fn.Name(), types.TypeString(typ, types.RelativeTo(pass.Pkg)), types.TypeString(typ, types.RelativeTo(pass.Pkg)))
}

// isFreshPointer reports &T{...} and new(T).
func isFreshPointer(pass *analysis.Pass, e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.UnaryExpr:
		_, ok := ast.Unparen(e.X).(*ast.CompositeLit)
		return e.Op == token.AND && ok
	case *ast.CallExpr:
		id, ok := ast.Unparen(e.Fun).(*ast.Ident)
		if !ok {
			return false
		}
		b, ok := pass.TypesInfo.Uses[id].(*types.Builtin)
		return ok && b.Name() == "new"
	}
	return false
}

// hasIsMethod reports whether typ has an Is(error) bool method.
func hasIsMethod(typ types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(typ, true, nil, "Is")
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	sig := fn.Type().(*types.Signature)
	return sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), types.Universe.Lookup("error").Type()) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool])
}

// checkResults reports an exported function or method whose result is
// a pointer to a type that implements error.
func checkResults(pass *analysis.Pass, fn *ast.FuncDecl) {
	if !fn.Name.IsExported() || fn.Type.Results == nil {
		return
	}
	for _, field := range fn.Type.Results.List {
		typ := pass.TypesInfo.TypeOf(field.Type)
		if _, ok := typ.(*types.Pointer); !ok || !types.Implements(typ, errorType) {
			continue
		}
		pass.Reportf(field.Type.Pos(), "%s returns %s: return it as error, a nil %s in an error is not nil (err-identity)",
			fn.Name.Name, types.TypeString(typ, types.RelativeTo(pass.Pkg)), types.TypeString(typ, types.RelativeTo(pass.Pkg)))
	}
}
