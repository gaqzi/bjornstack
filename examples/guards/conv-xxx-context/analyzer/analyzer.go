// Package analyzer reports an exported Xxx beside an exported
// XxxContext that is not a deprecated one-line call of it.
//
// Rule: languages/go.md ctx-retrofit (heading "Context"): when callers
// you don't control keep an exported function that gained a ctx, add
// XxxContext beside it, "keep the old function working by calling the
// new one with context.Background(), and mark the old one deprecated".
// The name pair says a retrofit happened, so the old form's shape is a
// binary check. Catalog row c-ctx-retrofit, convention v-xxx-context.
package analyzer

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports, for each exported function or method Xxx whose
// package (or receiver type) also has an exported XxxContext, an Xxx
// with no "Deprecated:" paragraph in its doc, and an Xxx whose body is
// not one statement calling XxxContext with context.Background() as
// its first argument.
var Analyzer = &analysis.Analyzer{
	Name: "ctxretrofit",
	Doc:  "reports an Xxx beside XxxContext that is not a deprecated call of it with context.Background() (languages/go.md ctx-retrofit)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	funcs := map[string]*ast.FuncDecl{}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.IsExported() {
				funcs[key(fn, fn.Name.Name)] = fn
			}
		}
	}
	// Report in source order, not map order.
	keys := slices.SortedFunc(maps.Keys(funcs), func(a, b string) int { return int(funcs[a].Pos() - funcs[b].Pos()) })
	for _, k := range keys {
		old := funcs[k]
		ctxForm, ok := funcs[k+"Context"]
		if !ok || strings.HasSuffix(old.Name.Name, "Context") {
			continue
		}
		if !deprecated(old.Doc) {
			pass.Reportf(old.Name.Pos(), "%s has %s beside it but no Deprecated: paragraph in its doc (ctx-retrofit)", old.Name.Name, ctxForm.Name.Name)
		}
		if old.Body != nil && !callsWithBackground(pass, old.Body, pass.TypesInfo.Defs[ctxForm.Name]) {
			pass.Reportf(old.Name.Pos(), "%s must be one statement calling %s(context.Background(), ...) (ctx-retrofit)", old.Name.Name, ctxForm.Name.Name)
		}
	}
	return nil, nil
}

// key names a function by its receiver's base type and its name, so
// a method pairs only with a method of the same type.
func key(fn *ast.FuncDecl, name string) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return name
	}
	t := fn.Recv.List[0].Type
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	switch r := t.(type) {
	case *ast.IndexExpr:
		t = r.X
	case *ast.IndexListExpr:
		t = r.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name + "." + name
	}
	return "?." + name
}

// deprecated reports a doc comment with a paragraph that starts
// "Deprecated:", the form go doc and gopls recognise.
func deprecated(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	paragraphStart := true
	for _, line := range strings.Split(doc.Text(), "\n") {
		if paragraphStart && strings.HasPrefix(line, "Deprecated: ") {
			return true
		}
		paragraphStart = strings.TrimSpace(line) == ""
	}
	return false
}

// callsWithBackground reports a body of one statement, a call or a
// return of a call, to ctxFunc with context.Background() first.
func callsWithBackground(pass *analysis.Pass, body *ast.BlockStmt, ctxFunc types.Object) bool {
	if len(body.List) != 1 {
		return false
	}
	var call *ast.CallExpr
	switch s := body.List[0].(type) {
	case *ast.ExprStmt:
		call, _ = s.X.(*ast.CallExpr)
	case *ast.ReturnStmt:
		if len(s.Results) == 1 {
			call, _ = s.Results[0].(*ast.CallExpr)
		}
	}
	if call == nil || len(call.Args) == 0 || calleeObj(pass, call) != ctxFunc {
		return false
	}
	first, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok {
		return false
	}
	bg, ok := calleeObj(pass, first).(*types.Func)
	return ok && bg.Pkg() != nil && bg.Pkg().Path() == "context" && bg.Name() == "Background"
}

func calleeObj(pass *analysis.Pass, call *ast.CallExpr) types.Object {
	switch f := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		return pass.TypesInfo.Uses[f]
	case *ast.SelectorExpr:
		obj := pass.TypesInfo.Uses[f.Sel]
		if fn, ok := obj.(*types.Func); ok {
			return fn.Origin()
		}
		return obj
	}
	return nil
}
