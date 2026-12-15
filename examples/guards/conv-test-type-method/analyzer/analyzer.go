// Package analyzer reports a test case name that repeats the type or
// method its outer test already names.
//
// Rule: languages/go.md test-case-names (heading "Unit tests and
// coordinators"): a case name leaves out what the outer
// Test<Type>_<Method> already says, its type and method. With the
// outer name fixed by go.md test-names, the type and method are known
// words, so finding them in a case name is a binary check. Catalog
// row c-test-case-names, convention v-test-type-method.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports, in TestXxx_Yyy(t *testing.T) bodies in _test.go
// files, a constant case name (the first argument to t.Run, or a
// composite literal's name field) that holds the type or the method
// as a word, case ignored.
var Analyzer = &analysis.Analyzer{
	Name: "casenames",
	Doc:  "reports case names that repeat the outer test's type or method (languages/go.md test-case-names)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !isTestFunc(pass, fn) {
				continue
			}
			parts := outerWords(fn.Name.Name)
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					if isTRun(pass, n) && len(n.Args) > 0 {
						check(pass, fn.Name.Name, parts, n.Args[0])
					}
				case *ast.KeyValueExpr:
					if key, ok := n.Key.(*ast.Ident); ok && key.Name == "name" {
						check(pass, fn.Name.Name, parts, n.Value)
					}
				}
				return true
			})
		}
	}
	return nil, nil
}

// outerWords splits an outer test name into the phrases a case name
// must leave out: TestLineItem_Total gives [["line" "item"] ["total"]].
// A test with no underscore, TestParse, gives its one name.
func outerWords(testName string) [][]string {
	rest := strings.TrimPrefix(testName, "Test")
	var phrases [][]string
	for _, part := range strings.Split(rest, "_") {
		if words := camelWords(part); len(words) > 0 {
			phrases = append(phrases, words)
		}
	}
	return phrases
}

// camelWords splits LineItem into line and item, and HTTPClient into
// http and client.
func camelWords(s string) []string {
	var words []string
	runes := []rune(s)
	start := 0
	for i := 1; i <= len(runes); i++ {
		boundary := i == len(runes) ||
			(unicode.IsUpper(runes[i]) && (unicode.IsLower(runes[i-1]) || (i+1 < len(runes) && unicode.IsLower(runes[i+1]))))
		if boundary {
			if start < i {
				words = append(words, strings.ToLower(string(runes[start:i])))
			}
			start = i
		}
	}
	return words
}

// repeated returns the first phrase that appears in caseName as
// whole, consecutive words, case ignored, joined by spaces; "" when
// none does.
func repeated(caseName string, phrases [][]string) string {
	words := strings.FieldsFunc(strings.ToLower(caseName), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, phrase := range phrases {
		for i := 0; i+len(phrase) <= len(words); i++ {
			if equalWords(words[i:i+len(phrase)], phrase) {
				return strings.Join(phrase, " ")
			}
		}
	}
	return ""
}

func equalWords(a, b []string) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func check(pass *analysis.Pass, testName string, phrases [][]string, expr ast.Expr) {
	value := pass.TypesInfo.Types[expr].Value
	if value == nil || value.Kind() != constant.String {
		return
	}
	name := constant.StringVal(value)
	if word := repeated(name, phrases); word != "" {
		pass.Reportf(expr.Pos(), "case name %q repeats %q, which %s already says (test-case-names)", name, word, testName)
	}
}

// isTestFunc reports a top-level func TestXxx(t *testing.T).
func isTestFunc(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") || fn.Name.Name == "TestMain" {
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
