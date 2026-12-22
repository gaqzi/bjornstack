package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// EdgeVerb checks catalog row c-err-edge-verb (languages/go.md
// err-wrap-verb and err-unwrap, under "Go pitfalls"). Outside a
// //bs:edge package, fmt.Errorf passes an error with %w, never %v or
// %s. Inside one, %w is kept for ctx errors (ctx.Err(),
// context.Canceled, context.DeadlineExceeded) and for this module's own
// error identities (a package-level error variable it declares, or a
// value whose static type it declares), and no error type has an Unwrap
// method. A caller-supplied collaborator's error, which the rule also
// lets through with %w, takes //nolint:edgeverb // <why>. This module
// is the one pass.Module names, without the modules nested below its
// path (inThisModule says when one slips through); without it, only the
// package under analysis.
var EdgeVerb = &analysis.Analyzer{
	Name:     "edgeverb",
	Doc:      "checks the %w/%v choice and Unwrap methods against //bs:edge (c-err-edge-verb)",
	Run:      runEdgeVerb,
	Requires: []*analysis.Analyzer{Roles},
}

func runEdgeVerb(pass *analysis.Pass) (any, error) {
	edge := packageRole(pass, pass.Pkg).Edge
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				checkErrorf(pass, n, edge)
			case *ast.FuncDecl:
				if edge {
					checkUnwrap(pass, n)
				}
			}
			return true
		})
	}
	return nil, nil
}

func checkErrorf(pass *analysis.Pass, call *ast.CallExpr, edge bool) {
	if !isPkgFunc(pass, call.Fun, "fmt", "Errorf") || len(call.Args) == 0 {
		return
	}
	tv := pass.TypesInfo.Types[call.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return
	}
	verbs, ok := formatVerbs(constant.StringVal(tv.Value))
	if !ok {
		return
	}
	args := call.Args[1:]
	for i, verb := range verbs {
		if i >= len(args) || !isError(pass.TypesInfo.TypeOf(args[i])) {
			continue
		}
		switch {
		case !edge && (verb == 'v' || verb == 's'):
			pass.Reportf(args[i].Pos(), "error passed with %%%c outside a //bs:edge package: wrap it with %%w (edgeverb)", verb)
		case edge && verb == 'w' && !isCtxError(pass, args[i]) && !isOwnIdentity(pass, args[i]):
			pass.Reportf(args[i].Pos(), "error wrapped with %%w in a //bs:edge package: translate it with %%v, unless it is a ctx error, an error identity this module declares or a caller-supplied collaborator's (edgeverb)")
		}
	}
}

func checkUnwrap(pass *analysis.Pass, fn *ast.FuncDecl) {
	if fn.Recv == nil || fn.Name.Name != "Unwrap" {
		return
	}
	obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok {
		return
	}
	recv := obj.Signature().Recv().Type()
	if !types.Implements(recv, errorType()) {
		return
	}
	pass.Reportf(fn.Name.Pos(), "error type %s has an Unwrap method in a //bs:edge package: keep the outside message in Error() instead (edgeverb)", types.TypeString(recv, types.RelativeTo(pass.Pkg)))
}

// formatVerbs returns the verb letter for each argument a format
// string consumes, in order. It gives up (false) on explicit argument
// indexes and on * widths, which are rare in Errorf.
func formatVerbs(format string) ([]rune, bool) {
	var verbs []rune
	runes := []rune(format)
	for i := 0; i < len(runes); i++ {
		if runes[i] != '%' {
			continue
		}
		i++
		for i < len(runes) && isFlagOrWidth(runes[i]) {
			i++
		}
		if i >= len(runes) {
			break
		}
		switch runes[i] {
		case '%':
			continue
		case '[', '*':
			return nil, false
		}
		verbs = append(verbs, runes[i])
	}
	return verbs, true
}

func isFlagOrWidth(r rune) bool {
	return r == '+' || r == '-' || r == '#' || r == ' ' || r == '0' || r == '.' || (r >= '1' && r <= '9')
}

func isCtxError(pass *analysis.Pass, e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		return isPkgVar(pass, e, "context", "Canceled") || isPkgVar(pass, e, "context", "DeadlineExceeded")
	case *ast.CallExpr:
		sel, ok := e.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Err" {
			return false
		}
		return isContext(pass.TypesInfo.TypeOf(sel.X))
	}
	return false
}

// isOwnIdentity reports whether e is a package-level variable this
// module declares, or has a static type, or pointer to one, that it
// declares.
func isOwnIdentity(pass *analysis.Pass, e ast.Expr) bool {
	if v := packageVar(pass, e); v != nil && inThisModule(pass, v.Pkg()) {
		return true
	}
	t := types.Unalias(pass.TypesInfo.TypeOf(e))
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	named, ok := t.(*types.Named)
	return ok && inThisModule(pass, named.Obj().Pkg())
}

// packageVar returns the package-level variable e names, or nil.
func packageVar(pass *analysis.Pass, e ast.Expr) *types.Var {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return nil
	}
	v, ok := pass.TypesInfo.Uses[id].(*types.Var)
	if !ok || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() {
		return nil
	}
	return v
}

// inThisModule reports whether pkg, nil for a predeclared object, is
// the package under analysis or in its module: a dependency whose
// module path equals this one's, not one that is only below it, or,
// where no module path is recorded for it, whose package path is this
// module's path or below it.
func inThisModule(pass *analysis.Pass, pkg *types.Package) bool {
	if pkg == nil {
		return false
	}
	if pkg == pass.Pkg {
		return true
	}
	if pass.Module == nil || pass.Module.Path == "" {
		return false
	}
	if path, recorded := pass.ResultOf[Roles].(*RolesResult).modules[pkg]; recorded {
		return path == pass.Module.Path
	}
	// go vet passes on the facts of direct imports only, so a package
	// reached through another one has no recorded module and is judged by
	// its path. This misses only an identity of a nested module reached
	// through another package under go vet, which is accepted.
	return pkg.Path() == pass.Module.Path || strings.HasPrefix(pkg.Path(), pass.Module.Path+"/")
}

func isContext(t types.Type) bool {
	named, ok := t.(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "context" && named.Obj().Name() == "Context"
}

func errorType() *types.Interface {
	return types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
}

func isError(t types.Type) bool {
	return t != nil && types.Implements(t, errorType())
}

func isPkgFunc(pass *analysis.Pass, fun ast.Expr, path, name string) bool {
	sel, ok := ast.Unparen(fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	obj, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	return ok && obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}

func isPkgVar(pass *analysis.Pass, sel *ast.SelectorExpr, path, name string) bool {
	obj, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Var)
	return ok && obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}
