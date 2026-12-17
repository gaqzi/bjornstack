// Package analyzer reports an exported function that returns one of
// its package's error identities without naming it in its doc
// comment.
//
// Rule: languages/go.md doc-comments (heading "Pattern mappings"): an
// exported name's doc says how it fails, "including the error
// identities a caller may branch on"; and err-identity (heading
// "Errors"): "document it with the operation that returns it". The
// identity a function returns is visible in its body, so whether its
// doc names it is a binary check. Catalog row c-doc-content (the
// error-identity half), convention v-identity-documented.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports, for each exported function and method, every
// exported identity of its own package that its body returns (a
// package-level error variable, a composite literal of a package error
// type, or a fmt.Errorf %w wrap of such a variable) and that its doc
// comment does not name as a word.
var Analyzer = &analysis.Analyzer{
	Name: "docidentity",
	Doc:  "reports exported functions whose doc does not name the error identities they return (languages/go.md doc-comments)",
	Run:  run,
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !fn.Name.IsExported() {
				continue
			}
			doc := fn.Doc.Text()
			for _, name := range returnedIdentities(pass, fn.Body) {
				if !regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`).MatchString(doc) {
					pass.Reportf(fn.Name.Pos(), "%s returns %s, but its doc comment does not name it (doc-comments)", fn.Name.Name, name)
				}
			}
		}
	}
	return nil, nil
}

// returnedIdentities lists, in order and once each, the names of the
// package's identities that the function's own return statements
// hand back. A func literal's returns are its own.
func returnedIdentities(pass *analysis.Pass, body *ast.BlockStmt) []string {
	var names []string
	seen := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			for _, result := range n.Results {
				if name := identity(pass, result); name != "" && !seen[name] {
					seen[name] = true
					names = append(names, name)
				}
			}
		}
		return true
	})
	return names
}

// identity returns the name of the package identity expr is, or "".
func identity(pass *analysis.Pass, expr ast.Expr) string {
	expr = ast.Unparen(expr)
	if u, ok := expr.(*ast.UnaryExpr); ok {
		expr = ast.Unparen(u.X)
	}
	switch e := expr.(type) {
	case *ast.Ident:
		return sentinel(pass, e)
	case *ast.CompositeLit:
		return errorTypeName(pass, pass.TypesInfo.TypeOf(e))
	case *ast.CallExpr:
		return wrapped(pass, e)
	}
	return ""
}

// sentinel returns id's name when it is an exported package-level
// variable of this package whose type is an error. An unexported one
// is matched only inside the package (err-identity), so no caller
// branches on it.
func sentinel(pass *analysis.Pass, id *ast.Ident) string {
	v, ok := pass.TypesInfo.Uses[id].(*types.Var)
	if !ok || !v.Exported() || v.Pkg() != pass.Pkg || v.Parent() != pass.Pkg.Scope() || !types.Implements(v.Type(), errorType) {
		return ""
	}
	return v.Name()
}

// errorTypeName returns the name of t when it is an exported named
// type of this package that implements error itself or through its
// pointer.
func errorTypeName(pass *analysis.Pass, t types.Type) string {
	named, ok := t.(*types.Named)
	if !ok || !named.Obj().Exported() || named.Obj().Pkg() != pass.Pkg {
		return ""
	}
	if !types.Implements(named, errorType) && !types.Implements(types.NewPointer(named), errorType) {
		return ""
	}
	return named.Obj().Name()
}

// wrapped returns the sentinel that fmt.Errorf wraps with %w, or "".
func wrapped(pass *analysis.Pass, call *ast.CallExpr) string {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || len(call.Args) < 2 {
		return ""
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" || fn.Name() != "Errorf" {
		return ""
	}
	format := pass.TypesInfo.Types[call.Args[0]].Value
	if format == nil || format.Kind() != constant.String || !strings.Contains(constant.StringVal(format), "%w") {
		return ""
	}
	for _, arg := range call.Args[1:] {
		if id, ok := ast.Unparen(arg).(*ast.Ident); ok {
			if name := sentinel(pass, id); name != "" {
				return name
			}
		}
	}
	return ""
}
