// Package ctxkeys is a go/analysis analyzer for two catalog rules
// (docs/guards/go-catalog.md, build order 25):
//
//   - b-ctx-key-unexported: the key passed to context.WithValue has an
//     unexported type declared in the calling package (languages/go.md
//     ctx-scope). Built-in key types are left to staticcheck SA1029.
//   - b-ctx-background: context.Background() is called only in func
//     main of package main, in an init function, in TestMain, and in a
//     function whose doc comment marks it Deprecated (the old form an
//     XxxContext retrofit keeps working) (languages/go.md ctx-sources,
//     ctx-retrofit).
package ctxkeys

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports exported or foreign ctx key types and
// context.Background() outside the places ctx-sources allows.
var Analyzer = &analysis.Analyzer{
	Name:     "ctxkeys",
	Doc:      "ctx keys have unexported local types; context.Background only in main, init, TestMain and deprecated shims",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	insp.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		call := n.(*ast.CallExpr)
		switch contextFunc(pass, call) {
		case "WithValue":
			checkKey(pass, call)
		case "Background":
			if !backgroundAllowed(pass, enclosingFunc(stack)) {
				pass.Reportf(call.Pos(), "b-ctx-background: context.Background() outside main, init, TestMain or a deprecated shim; take ctx from the caller (go.md ctx-sources)")
			}
		}
		return true
	})
	return nil, nil
}

// contextFunc returns the name of the context package function call
// calls, or "".
func contextFunc(pass *analysis.Pass, call *ast.CallExpr) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "context" {
		return ""
	}
	return fn.Name()
}

func checkKey(pass *analysis.Pass, call *ast.CallExpr) {
	if len(call.Args) < 2 {
		return
	}
	key := call.Args[1]
	t := types.Unalias(pass.TypesInfo.TypeOf(key))
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok {
		return
	}
	obj := named.Obj()
	switch {
	case obj.Pkg() == nil:
		return
	case obj.Pkg() != pass.Pkg:
		pass.Reportf(key.Pos(), "b-ctx-key-unexported: ctx key type %s.%s is declared in another package; declare an unexported key type beside the setter and getter (go.md ctx-scope)", obj.Pkg().Name(), obj.Name())
	case obj.Exported():
		pass.Reportf(key.Pos(), "b-ctx-key-unexported: ctx key type %s is exported; use an unexported key type (go.md ctx-scope)", obj.Name())
	}
}

// enclosingFunc returns the innermost named function declaration on the
// stack; function literals count as part of it.
func enclosingFunc(stack []ast.Node) *ast.FuncDecl {
	for i := len(stack) - 1; i >= 0; i-- {
		if fd, ok := stack[i].(*ast.FuncDecl); ok {
			return fd
		}
	}
	return nil
}

func backgroundAllowed(pass *analysis.Pass, fd *ast.FuncDecl) bool {
	if fd == nil {
		return false // a package-level var initialiser
	}
	name := fd.Name.Name
	file := pass.Fset.File(fd.Pos()).Name()
	switch {
	case fd.Recv != nil:
	case name == "main" && pass.Pkg.Name() == "main":
		return true
	case name == "init":
		return true
	case name == "TestMain" && strings.HasSuffix(file, "_test.go"):
		return true
	}
	return deprecated(fd.Doc)
}

func deprecated(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, line := range strings.Split(doc.Text(), "\n") {
		if strings.HasPrefix(line, "Deprecated: ") {
			return true
		}
	}
	return false
}
