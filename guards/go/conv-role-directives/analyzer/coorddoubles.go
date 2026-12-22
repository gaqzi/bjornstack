package analyzer

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// CoordDoubles checks the doubled half of catalog row c-coord-doubles
// (languages/go.md coord-doubles and iface-consumer). A
// //bs:coordinator type's fields are interfaces, func types or settings
// (a basic type such as string, int or time.Duration). In test files,
// each argument to a coordinator's constructor (a New* function
// returning the type) is a func value, a value of a type declared in
// a _test.go file or in a testsetup/a package, t.Context(), or a basic-typed
// setting (nil is not one).
var CoordDoubles = &analysis.Analyzer{
	Name:     "coorddoubles",
	Doc:      "reports concrete collaborators of //bs:coordinator types, in fields and in test constructor calls (c-coord-doubles)",
	Run:      runCoordDoubles,
	Requires: []*analysis.Analyzer{Roles},
}

func runCoordDoubles(pass *analysis.Pass) (any, error) {
	for obj := range pass.ResultOf[Roles].(*RolesResult).Coordinators {
		checkFields(pass, obj)
	}
	for _, file := range pass.Files {
		if !isTestFile(pass, file) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok {
				checkConstructorCall(pass, call)
			}
			return true
		})
	}
	return nil, nil
}

func checkFields(pass *analysis.Pass, obj *types.TypeName) {
	if obj.Pkg() != pass.Pkg || isTestPos(pass, obj) {
		return
	}
	st, ok := obj.Type().Underlying().(*types.Struct)
	if !ok {
		return
	}
	for f := range st.Fields() {
		switch f.Type().Underlying().(type) {
		case *types.Interface, *types.Signature, *types.Basic:
			continue
		}
		pass.Reportf(f.Pos(), "coordinator %s field %s has concrete type %s: declare an interface or func type so tests can double it (coorddoubles)", obj.Name(), f.Name(), types.TypeString(f.Type(), types.RelativeTo(pass.Pkg)))
	}
}

func checkConstructorCall(pass *analysis.Pass, call *ast.CallExpr) {
	fn := calledFunc(pass, call.Fun)
	if fn == nil || !strings.HasPrefix(fn.Name(), "New") || fn.Signature().Recv() != nil {
		return
	}
	results := fn.Signature().Results()
	if results.Len() == 0 {
		return
	}
	coord := results.At(0).Type()
	if _, ok := coordinatorOf(pass, coord); !ok {
		return
	}
	for _, arg := range call.Args {
		if !isDoubleArg(pass, arg) {
			pass.Reportf(arg.Pos(), "argument to coordinator constructor %s is not a double: pass a func literal, a type declared in a _test.go file or testsetup/a, or t.Context() (coorddoubles)", fn.Name())
		}
	}
}

func calledFunc(pass *analysis.Pass, fun ast.Expr) *types.Func {
	switch fun := ast.Unparen(fun).(type) {
	case *ast.Ident:
		f, _ := pass.TypesInfo.Uses[fun].(*types.Func)
		return f
	case *ast.SelectorExpr:
		f, _ := pass.TypesInfo.Uses[fun.Sel].(*types.Func)
		return f
	}
	return nil
}

func isDoubleArg(pass *analysis.Pass, arg ast.Expr) bool {
	arg = ast.Unparen(arg)
	if _, ok := arg.(*ast.FuncLit); ok {
		return true
	}
	if call, ok := arg.(*ast.CallExpr); ok {
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Context" && isTestingT(pass.TypesInfo.TypeOf(sel.X)) {
			return true
		}
	}
	t := pass.TypesInfo.TypeOf(arg)
	if t == nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Kind() != types.UntypedNil
	case *types.Signature:
		return true
	}
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	if obj.Pkg() != nil && (strings.HasSuffix(obj.Pkg().Path(), "/testsetup/a") || obj.Pkg().Path() == "testsetup/a") {
		return true
	}
	return isTestPos(pass, obj)
}

// isTestPos reports whether obj is declared in a _test.go file. Objects
// from another package carry their position through export data.
func isTestPos(pass *analysis.Pass, obj types.Object) bool {
	return strings.HasSuffix(pass.Fset.Position(obj.Pos()).Filename, "_test.go")
}

func isTestingT(t types.Type) bool {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "testing" && (named.Obj().Name() == "T" || named.Obj().Name() == "B")
}
