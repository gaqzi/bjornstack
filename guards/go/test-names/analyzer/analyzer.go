// Package analyzer reports test names that break languages/go.md
// test-names.
//
// Rule: languages/go.md test-names (heading "Unit tests and
// coordinators"). The outer test is named Test<Type>_<Method>,
// Test<Type>, Test<Func> or Test<Feature>, alone or followed by a
// sentence, and a t.Run case name keeps out "/", which splits a -run
// filter, and non-printing characters.
//
// testname.Split reads a name into those parts.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/gaqzi/bjornstack/guards/go/internal/testname"
)

// Analyzer checks TestXxx function names and the literal case names
// passed to t.Run or kept in a composite literal's name field, in
// _test.go files only.
var Analyzer = &analysis.Analyzer{
	Name: "testnames",
	Doc: "reports outer tests not named Test<Subject> or Test<Type>_<Method>, alone or followed by a sentence, " +
		"and case names holding '/' or non-printing characters (languages/go.md test-names). " +
		"After Test, the part before the first '_' is the type, function or feature, the next part is the method " +
		"when it starts with a capital, and every other part is a word of the sentence, so a sentence that starts " +
		"with a capitalised name (TestRun_Tailscale_is_missing) has that name read as the method",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && isTestFunc(pass, fn) {
				checkTestName(pass, fn.Name)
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

// checkTestName reports a test function name that is badly formed or
// spells a method in lower case.
func checkTestName(pass *analysis.Pass, ident *ast.Ident) {
	name := testname.Split(ident.Name)
	if !isWellFormed(name) || lowersMethod(pass.Pkg, name) {
		pass.Reportf(ident.Pos(), "test %s is not named Test<Type>_<Method> (test-names)", ident.Name)
	}
}

// isWellFormed reports a subject starting with a capital, followed by no
// sentence or by one with no empty part and a lower-case word.
func isWellFormed(name testname.Name) bool {
	if !startsWith(name.Subject, unicode.IsUpper) {
		return false
	}
	if len(name.Sentence) == 0 {
		return true
	}
	return !slices.Contains(name.Sentence, "") && slices.ContainsFunc(name.Sentence, func(word string) bool {
		return startsWith(word, unicode.IsLower)
	})
}

func startsWith(s string, is func(rune) bool) bool {
	first, _ := utf8.DecodeRuneInString(s)
	return is(first)
}

// lowersMethod reports a well-formed Test<Type>_<word> whose word is, but
// for case, an exported method of that type in the package under test,
// with no method of exactly that name.
func lowersMethod(testPkg *types.Package, name testname.Name) bool {
	if name.Method != "" || len(name.Sentence) != 1 {
		return false
	}
	// With no package under test, Scope is the universe scope, which
	// holds no name that starts with a capital.
	typeName, ok := packageUnderTest(testPkg).Scope().Lookup(name.Subject).(*types.TypeName)
	if !ok {
		return false
	}
	word, folded := name.Sentence[0], false
	// IntuitiveMethodSet includes the methods with a pointer receiver.
	for _, method := range typeutil.IntuitiveMethodSet(typeName.Type(), nil) {
		obj := method.Obj()
		if obj.Name() == word {
			return false
		}
		folded = folded || obj.Exported() && strings.EqualFold(obj.Name(), word)
	}
	return folded
}

// packageUnderTest is testPkg itself, or, for an external test package,
// its import of the package it is named after; nil when it has none.
func packageUnderTest(testPkg *types.Package) *types.Package {
	if !strings.HasSuffix(testPkg.Name(), "_test") {
		return testPkg
	}
	path := strings.TrimSuffix(testPkg.Path(), "_test")
	for _, imported := range testPkg.Imports() {
		if imported.Path() == path {
			return imported
		}
	}
	return nil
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
