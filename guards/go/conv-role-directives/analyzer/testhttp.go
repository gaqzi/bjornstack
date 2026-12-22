package analyzer

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// TestHTTP checks catalog row c-test-http (languages/go.md test-http,
// under "Black-box tests"), with black-box tests under an internal/test path:
//
//   - a unit test (a _test.go file in a package not under
//     internal/test) that passes the package under test's handler to
//     httptest.NewServer fails: call ServeHTTP;
//   - the tests of a //bs:edge package that calls a network service (a
//     non-test file imports one, see CallsNetworkService) start an
//     httptest server or a testcontainers container somewhere, and
//     declare no type that implements an interface the edge package
//     declares (a hand-written imitation of the client it wraps).
var TestHTTP = &analysis.Analyzer{
	Name:     "testhttp",
	Doc:      "checks how handler and //bs:edge packages are tested (c-test-http)",
	Run:      runTestHTTP,
	Requires: []*analysis.Analyzer{Roles},
}

var serverFuncs = []string{"NewServer", "NewTLSServer", "NewUnstartedServer"}

// underInternalTest reports whether the import path has the element
// internal followed by test, where the black-box tests live.
func underInternalTest(path string) bool {
	elems := strings.Split(path, "/")
	for i := 1; i < len(elems); i++ {
		if elems[i-1] == "internal" && elems[i] == "test" {
			return true
		}
	}
	return false
}

func runTestHTTP(pass *analysis.Pass) (any, error) {
	var testFiles []*ast.File
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			testFiles = append(testFiles, file)
		}
	}
	if len(testFiles) == 0 {
		return nil, nil
	}
	under := packageUnderTest(pass)
	blackBox := underInternalTest(pass.Pkg.Path())
	startsServer := false
	for _, file := range testFiles {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if isServerCall(pass, call) {
				startsServer = true
				if !blackBox && under != nil && len(call.Args) == 1 && isHandlerFrom(pass, call.Args[0], under) {
					pass.Reportf(call.Pos(), "unit test serves %s's own handler with httptest: call ServeHTTP with httptest.NewRecorder (testhttp)", under.Name())
				}
			}
			if isContainerCall(pass, call) {
				startsServer = true
			}
			return true
		})
	}
	if under == nil {
		return nil, nil
	}
	if role := packageRole(pass, under); !role.Edge || !role.CallsNetwork {
		return nil, nil
	}
	if !startsServer {
		pass.Reportf(testFiles[0].Name.Pos(), "tests of //bs:edge package %s start no httptest server or container: test it through the real client against a test server (testhttp)", under.Name())
	}
	checkImitations(pass, testFiles, under)
	return nil, nil
}

// packageUnderTest returns the package a test package tests: the
// package itself for in-package tests, the imported package for an
// external foo_test package, nil when there is none.
func packageUnderTest(pass *analysis.Pass) *types.Package {
	if !strings.HasSuffix(pass.Pkg.Path(), "_test") {
		return pass.Pkg
	}
	path := strings.TrimSuffix(pass.Pkg.Path(), "_test")
	for _, imp := range pass.Pkg.Imports() {
		if imp.Path() == path {
			return imp
		}
	}
	return nil
}

func isServerCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := calledFunc(pass, call.Fun)
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "net/http/httptest" && slices.Contains(serverFuncs, fn.Name())
}

func isContainerCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := calledFunc(pass, call.Fun)
	return fn != nil && fn.Pkg() != nil && strings.HasPrefix(fn.Pkg().Path(), "github.com/testcontainers/testcontainers-go")
}

// isHandlerFrom reports whether arg comes from pkg: a value of a type
// pkg declares, a call to a function pkg declares, or either wrapped in
// a conversion such as http.HandlerFunc(pkg.Handle).
func isHandlerFrom(pass *analysis.Pass, arg ast.Expr, pkg *types.Package) bool {
	arg = ast.Unparen(arg)
	if call, ok := arg.(*ast.CallExpr); ok {
		if tv := pass.TypesInfo.Types[call.Fun]; tv.IsType() && len(call.Args) == 1 {
			return isHandlerFrom(pass, call.Args[0], pkg)
		}
		if fn := calledFunc(pass, call.Fun); fn != nil && fn.Pkg() == pkg {
			return true
		}
	}
	if sel, ok := arg.(*ast.SelectorExpr); ok {
		if obj := pass.TypesInfo.Uses[sel.Sel]; obj != nil && obj.Pkg() == pkg {
			return true
		}
	}
	return typePackage(pass.TypesInfo.TypeOf(arg)) == pkg.Path()
}

// checkImitations reports a type declared in the test files that
// implements a non-empty interface the edge package declares.
func checkImitations(pass *analysis.Pass, testFiles []*ast.File, edge *types.Package) {
	var ifaces []*types.TypeName
	for _, name := range edge.Scope().Names() {
		tn, ok := edge.Scope().Lookup(name).(*types.TypeName)
		if !ok || isTestPos(pass, tn) {
			continue
		}
		if it, ok := tn.Type().Underlying().(*types.Interface); ok && it.NumMethods() > 0 {
			ifaces = append(ifaces, tn)
		}
	}
	for _, file := range testFiles {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				obj, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
				if !ok || types.IsInterface(obj.Type()) {
					continue
				}
				for _, iface := range ifaces {
					it := iface.Type().Underlying().(*types.Interface)
					if types.Implements(obj.Type(), it) || types.Implements(types.NewPointer(obj.Type()), it) {
						pass.Reportf(ts.Name.Pos(), "test type %s imitates %s.%s, the client the edge wraps: test through the real client against a test server (testhttp)", obj.Name(), edge.Name(), iface.Name())
					}
				}
			}
		}
	}
}
