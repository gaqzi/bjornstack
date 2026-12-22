// Package analyzer reports panics that do not say which allowed case
// they are, and recover calls outside marked functions.
//
// Rule: languages/go.md fail-loud (heading "Unit tests and
// coordinators"), under convention v-panic-shape in
// guards/go/catalog.md ("Conventions that unlock guards"), catalog
// row c-fail-loud. A panic names a broken invariant ("invariant: ..."),
// is panic("unreachable"), sits in a Must* function, or unwinds with a
// type a //bs:recover function of the package asserts the recovered
// value to (a parser's own error type); recover sits only in a function
// marked //bs:recover, the parser's or the outermost middleware's.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer is the panicshape check.
var Analyzer = &analysis.Analyzer{
	Name: "panicshape",
	Doc:  "reports panics without an invariant: or unreachable message, and recover outside //bs:recover functions (languages/go.md fail-loud)",
	Run:  run,
}

const (
	marker          = "//bs:recover"
	invariantPrefix = "invariant: "
	unreachable     = "unreachable"
)

func run(pass *analysis.Pass) (any, error) {
	builder := isBuilderPackage(pass.Pkg.Path())
	unwinding := recoveredTypes(pass)
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			scope := enclosing{builder: builder}
			if fn, ok := decl.(*ast.FuncDecl); ok {
				scope.must = strings.HasPrefix(fn.Name.Name, "Must")
				scope.marked = hasMarker(fn.Doc)
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch builtinName(pass, call.Fun) {
				case "panic":
					if !scope.allowsAnyPanic() && !isAllowedMessage(pass, call.Args[0]) && !unwinds(pass, unwinding, call.Args[0]) {
						pass.Reportf(call.Pos(), "panic message is not a constant \"invariant: <what broke>\" or \"unreachable\": return an error, or name the invariant (c-fail-loud, languages/go.md fail-loud)")
					}
				case "recover":
					if !scope.marked {
						pass.Reportf(call.Pos(), "recover outside a //bs:recover function: only a parser's exported functions and the outermost middleware recover (c-fail-loud, languages/go.md fail-loud)")
					}
				}
				return true
			})
		}
	}
	return nil, nil
}

// enclosing is what the top-level declaration around a call allows.
type enclosing struct {
	must    bool // a Must* function: its panic is misuse at initialisation
	marked  bool // a //bs:recover function: it may recover and re-panic
	builder bool // a testsetup/a builder: it panics for a state not written yet
}

func (e enclosing) allowsAnyPanic() bool {
	return e.must || e.marked || e.builder
}

// isAllowedMessage reports whether arg is a string constant that names
// an invariant or says unreachable.
func isAllowedMessage(pass *analysis.Pass, arg ast.Expr) bool {
	tv, ok := pass.TypesInfo.Types[arg]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return false
	}
	msg := constant.StringVal(tv.Value)
	return msg == unreachable || (strings.HasPrefix(msg, invariantPrefix) && len(msg) > len(invariantPrefix))
}

// recoveredTypes returns the types that the package's //bs:recover
// functions assert a value to, in a type assertion or a type switch
// case. A panic with a value of one of them is the package unwinding to
// its own recover, as a parser does.
func recoveredTypes(pass *analysis.Pass) []types.Type {
	var found []types.Type
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !hasMarker(fn.Doc) {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.TypeAssertExpr:
					if n.Type != nil {
						found = append(found, pass.TypesInfo.TypeOf(n.Type))
					}
				case *ast.TypeSwitchStmt:
					for _, stmt := range n.Body.List {
						for _, expr := range stmt.(*ast.CaseClause).List {
							if t := pass.TypesInfo.TypeOf(expr); t != nil && !types.Identical(t, types.Typ[types.UntypedNil]) {
								found = append(found, t)
							}
						}
					}
				}
				return true
			})
		}
	}
	return found
}

// unwinds reports whether arg's type is one the package recovers.
func unwinds(pass *analysis.Pass, recovered []types.Type, arg ast.Expr) bool {
	t := pass.TypesInfo.TypeOf(arg)
	if t == nil {
		return false
	}
	for _, r := range recovered {
		if types.Identical(t, r) && !types.IsInterface(r) {
			return true
		}
	}
	return false
}

// builtinName returns "panic" or "recover" when fun is that builtin,
// not a shadowing declaration, and "" otherwise.
func builtinName(pass *analysis.Pass, fun ast.Expr) string {
	id, ok := ast.Unparen(fun).(*ast.Ident)
	if !ok {
		return ""
	}
	b, ok := pass.TypesInfo.Uses[id].(*types.Builtin)
	if !ok {
		return ""
	}
	return b.Name()
}

func hasMarker(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if c.Text == marker || strings.HasPrefix(c.Text, marker+" ") {
			return true
		}
	}
	return false
}

func isBuilderPackage(path string) bool {
	return path == "testsetup/a" || strings.HasSuffix(path, "/testsetup/a")
}
