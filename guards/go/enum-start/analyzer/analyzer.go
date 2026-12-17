// Package analyzer reports iota enums that start at zero.
//
// Rule: languages/go.md enum-start (heading "Go style"). An iota enum
// starts at one, Add Operation = iota + 1, so an unset value is not a
// valid member and is caught. Start at zero only where the zero value
// is the right default.
package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports a const block whose first spec is a bare iota and
// declares a constant of a named integer type. A first spec named _
// (the skip-zero idiom) is left alone, since it already keeps zero out
// of the enum.
var Analyzer = &analysis.Analyzer{
	Name: "enumstart",
	Doc:  "reports iota enums of a named integer type whose first member is zero (languages/go.md enum-start)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST || len(gen.Specs) == 0 {
				continue
			}
			spec := gen.Specs[0].(*ast.ValueSpec)
			if len(spec.Values) != 1 || !isIota(pass, spec.Values[0]) || len(spec.Names) == 0 {
				continue
			}
			first := spec.Names[0]
			if first.Name == "_" {
				continue
			}
			obj, ok := pass.TypesInfo.Defs[first].(*types.Const)
			if !ok || !isNamedInteger(obj.Type()) {
				continue
			}
			pass.Reportf(first.Pos(), "enum %[1]s starts at zero, so an unset %[1]s reads as %[2]s: start at iota + 1, or add //nolint:enumstart // <why zero is the right default> (enum-start)", obj.Type().(*types.Named).Obj().Name(), first.Name)
		}
	}
	return nil, nil
}

func isIota(pass *analysis.Pass, expr ast.Expr) bool {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok || id.Name != "iota" {
		return false
	}
	_, ok = pass.TypesInfo.Uses[id].(*types.Const)
	return ok && pass.TypesInfo.Uses[id].Parent() == types.Universe
}

func isNamedInteger(t types.Type) bool {
	if _, ok := t.(*types.Named); !ok {
		return false
	}
	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Info()&types.IsInteger != 0
}
