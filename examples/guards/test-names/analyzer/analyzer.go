// Package analyzer reports test names that break languages/go.md
// test-names.
//
// Rule: languages/go.md test-names (heading "Unit tests and
// coordinators"). The outer test is named Test<Type>_<Method>, and a
// t.Run case name keeps out "/", which splits a -run filter, and
// non-printing characters.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// Analyzer checks TestXxx function names and the literal case names
// passed to t.Run or kept in a composite literal's name field, in
// _test.go files only.
var Analyzer = &analysis.Analyzer{
	Name: "testnames",
	Doc:  "reports outer tests not named Test<Type>_<Method> and case names holding '/' or non-printing characters (languages/go.md test-names)",
	Run:  run,
}

var outerName = regexp.MustCompile(`^Test[A-Z][A-Za-z0-9]*(_[A-Z][A-Za-z0-9]*)?$`)

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && isTestFunc(pass, fn) && !outerName.MatchString(fn.Name.Name) {
				pass.Reportf(fn.Name.Pos(), "test %s is not named Test<Type>_<Method> (test-names)", fn.Name.Name)
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if isTRun(pass, n) && len(n.Args) > 0 {
					checkCaseName(pass, n.Args[0])
				}
			case *ast.KeyValueExpr:
				if key, ok := n.Key.(*ast.Ident); ok && key.Name == "name" {
					checkCaseName(pass, n.Value)
				}
			}
			return true
		})
	}
	return nil, nil
}

// isTestFunc reports a top-level func TestXxx(t *testing.T), the shape
// go test runs. TestMain takes *testing.M and is left out by that.
func isTestFunc(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") {
		return false
	}
	params := fn.Type.Params.List
	if len(params) != 1 || len(params[0].Names) > 1 {
		return false
	}
	return isTestingT(pass.TypesInfo.TypeOf(params[0].Type))
}

func isTRun(pass *analysis.Pass, call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Run" {
		return false
	}
	return isTestingT(pass.TypesInfo.TypeOf(sel.X))
}

func isTestingT(t types.Type) bool {
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "testing" && obj.Name() == "T"
}

// checkCaseName reports a constant string case name holding "/" or a
// non-printing rune. A name built at run time is not judged.
func checkCaseName(pass *analysis.Pass, expr ast.Expr) {
	value := pass.TypesInfo.Types[expr].Value
	if value == nil || value.Kind() != constant.String {
		return
	}
	name := constant.StringVal(value)
	if strings.Contains(name, "/") {
		pass.Reportf(expr.Pos(), "case name %q holds '/', which splits a -run filter (test-names)", name)
		return
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			pass.Reportf(expr.Pos(), "case name %q holds a non-printing character %U (test-names)", name, r)
			return
		}
	}
}
