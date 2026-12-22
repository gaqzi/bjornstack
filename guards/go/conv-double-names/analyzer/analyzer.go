// Package analyzer reports test doubles exported from production code.
//
// Convention v-double-names (guards/go/catalog.md, "Conventions
// that unlock guards"): a test double's type name starts fake, stub,
// spy or mock, capitalised only under testsetup/a. It makes one half of
// languages/go.md doubles-home (heading "Unit tests and coordinators")
// checkable: "No production package exports a test double", and a
// package <pkg>test holds only its compliance suite and helpers
// published for tests outside the module.
package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports an exported Fake/Stub/Spy/Mock type in a non-test
// file outside testsetup/a, and anything a <pkg>test package exports other
// than <Iface>Test suites and the names given to -helpers.
var Analyzer = &analysis.Analyzer{
	Name: "doublenames",
	Doc:  "reports exported test doubles outside testsetup/a and extra exports from <pkg>test packages (v-double-names, languages/go.md doubles-home)",
	Run:  run,
}

var helpers string

func init() {
	Analyzer.Flags.StringVar(&helpers, "helpers", "", "comma-separated names a <pkg>test package may export for tests outside the module")
}

var doubleName = regexp.MustCompile(`^(Fake|Stub|Spy|Mock)([A-Z0-9_]|$)`)

func run(pass *analysis.Pass) (any, error) {
	inTestA := strings.HasSuffix(pass.Pkg.Path(), "/testsetup/a") || pass.Pkg.Path() == "testsetup/a"
	testPkg := isTestPackage(pass.Pkg.Name())
	allowed := map[string]bool{}
	for _, h := range strings.Split(helpers, ",") {
		allowed[strings.TrimSpace(h)] = true
	}

	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			for _, id := range exportedNames(decl) {
				switch {
				case !inTestA && doubleName.MatchString(id.Name):
					pass.Reportf(id.Pos(), "%s is a test double exported from production code: keep it unexported in the test file that uses it, or move it to testsetup/a (v-double-names)", id.Name)
				case testPkg && !allowed[id.Name] && !isSuite(pass, id):
					pass.Reportf(id.Pos(), "%s exported from %s: a <pkg>test package exports only <Iface>Test suites and listed helpers (v-double-names)", id.Name, pass.Pkg.Name())
				}
			}
		}
	}
	return nil, nil
}

// isTestPackage reports a package named <pkg>test, such as ledgertest.
func isTestPackage(name string) bool {
	return strings.HasSuffix(name, "test") && len(name) > len("test")
}

// isSuite reports a function named <Iface>Test whose first parameter
// is *testing.T.
func isSuite(pass *analysis.Pass, id *ast.Ident) bool {
	fn, ok := pass.TypesInfo.Defs[id].(*types.Func)
	if !ok || !strings.HasSuffix(id.Name, "Test") || id.Name == "Test" {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Params().Len() == 0 {
		return false
	}
	ptr, ok := sig.Params().At(0).Type().(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "testing" && named.Obj().Name() == "T"
}

// exportedNames returns the exported top-level names a declaration
// introduces; methods are not package-level names.
func exportedNames(decl ast.Decl) []*ast.Ident {
	var ids []*ast.Ident
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil && d.Name.IsExported() {
			ids = append(ids, d.Name)
		}
	case *ast.GenDecl:
		if d.Tok == token.IMPORT {
			return nil
		}
		for _, spec := range d.Specs {
			switch s := spec.(type) {
			case *ast.TypeSpec:
				if s.Name.IsExported() {
					ids = append(ids, s.Name)
				}
			case *ast.ValueSpec:
				for _, n := range s.Names {
					if n.IsExported() {
						ids = append(ids, n)
					}
				}
			}
		}
	}
	return ids
}
