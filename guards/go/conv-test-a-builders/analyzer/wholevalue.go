package analyzer

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// WholeValue checks catalog row c-test-whole-value (languages/go.md
// test-whole-value, under "Unit tests and coordinators";
// strategies/whole-object-assertion.md). In _test.go files:
//
//   - a composite literal of a type a testsetup/a builder builds fails: use
//     the builder, or add the missing With* method;
//   - require.Equal or assert.Equal whose expected and actual arguments
//     select the same field (want.Total, got.Total) fails, unless the
//     field is a func or a float (Whole-Object Assertion step 2).
var WholeValue = &analysis.Analyzer{
	Name:     "wholevalue",
	Doc:      "reports struct literals of builder types and field-by-field Equal in tests (c-test-whole-value)",
	Run:      runWholeValue,
	Requires: []*analysis.Analyzer{Builders},
}

var equalFuncs = map[string]bool{
	"github.com/stretchr/testify/require.Equal": true,
	"github.com/stretchr/testify/assert.Equal":  true,
}

func runWholeValue(pass *analysis.Pass) (any, error) {
	builders := pass.ResultOf[Builders].(*BuildersResult)
	for _, file := range pass.Files {
		if !isTestFile(pass, file) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				if b, ok := builders.ByBuilt[namedKey(pass.TypesInfo.TypeOf(n))]; ok {
					pass.Reportf(n.Pos(), "struct literal of %s, which testsetup/a builds: use a.%s or add the With* method it lacks (wholevalue)", typeName(pass.TypesInfo.TypeOf(n)), builderCall(b))
				}
			case *ast.CallExpr:
				checkFieldEqual(pass, n)
			}
			return true
		})
	}
	return nil, nil
}

func checkFieldEqual(pass *analysis.Pass, call *ast.CallExpr) {
	fn := calledFunc(pass, call.Fun)
	if fn == nil || fn.Pkg() == nil || !equalFuncs[fn.Pkg().Path()+"."+fn.Name()] || len(call.Args) < 3 {
		return
	}
	want, ok1 := fieldSelection(pass, call.Args[1])
	got, ok2 := fieldSelection(pass, call.Args[2])
	if !ok1 || !ok2 || want != got {
		return
	}
	switch u := want.Type().Underlying().(type) {
	case *types.Signature:
		return
	case *types.Basic:
		if u.Info()&types.IsFloat != 0 {
			return
		}
	}
	pass.Reportf(call.Pos(), "%s compares one field, %s: compare the whole value built from the same builder (wholevalue)", fn.Name(), want.Name())
}

func fieldSelection(pass *analysis.Pass, e ast.Expr) (*types.Var, bool) {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	s, ok := pass.TypesInfo.Selections[sel]
	if !ok || s.Kind() != types.FieldVal {
		return nil, false
	}
	v, ok := s.Obj().(*types.Var)
	return v, ok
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

func typeName(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if named, ok := t.(*types.Named); ok {
		return named.Obj().Pkg().Name() + "." + named.Obj().Name()
	}
	return t.String()
}

// builderCall names the builder's constructor by convention: the
// builder's name without its Builder suffix, as in a.Order().
func builderCall(b Builder) string {
	name := b.Name
	if len(name) > len("Builder") && name[len(name)-len("Builder"):] == "Builder" {
		name = name[:len(name)-len("Builder")]
	}
	return name + "()"
}
