// Package analyzer reports testify mocks set up with .On without a
// .Test(t) call.
//
// Rule: languages/go.md coord-doubles (heading "Unit tests and
// coordinators"). A testify/mock double calls .Test(t) before use, so
// an unexpected call fails the test instead of panicking.
package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports, per function, a local variable whose type embeds
// mock.Mock, on which On is called, with no Test call on it in the same
// function, unless the variable was built by a call that is passed a
// *testing.T (a constructor such as mockery's NewMockX(t), which calls
// Test itself).
var Analyzer = &analysis.Analyzer{
	Name: "mocktestt",
	Doc:  "reports testify mocks set up with .On but never given .Test(t) (languages/go.md coord-doubles)",
	Run:  run,
}

const mockPkg = "github.com/stretchr/testify/mock"

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				checkFunc(pass, fn.Body)
			}
		}
	}
	return nil, nil
}

func checkFunc(pass *analysis.Pass, body *ast.BlockStmt) {
	firstOn := map[types.Object]token.Pos{}
	tested := map[types.Object]bool{}
	var order []types.Object
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if i < len(n.Rhs) && len(n.Lhs) == len(n.Rhs) && passesT(pass, n.Rhs[i]) {
					if obj := identObj(pass, lhs); obj != nil {
						tested[obj] = true
					}
				}
			}
		case *ast.CallExpr:
			sel, ok := n.Fun.(*ast.SelectorExpr)
			if !ok || !isMockMethod(pass, sel) {
				return true
			}
			obj := identObj(pass, sel.X)
			if obj == nil {
				return true
			}
			switch sel.Sel.Name {
			case "Test":
				tested[obj] = true
			case "On":
				if _, seen := firstOn[obj]; !seen {
					firstOn[obj] = n.Pos()
					order = append(order, obj)
				}
			}
		}
		return true
	})
	for _, obj := range order {
		if !tested[obj] {
			pass.Reportf(firstOn[obj], "mock %s is set up with On but never given .Test(t): an unexpected call panics instead of failing the test (coord-doubles)", obj.Name())
		}
	}
}

// isMockMethod reports a selector naming a method promoted from
// testify's mock.Mock.
func isMockMethod(pass *analysis.Pass, sel *ast.SelectorExpr) bool {
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != mockPkg {
		return false
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	ptr, ok := recv.Type().(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	return ok && named.Obj().Name() == "Mock"
}

func identObj(pass *analysis.Pass, expr ast.Expr) types.Object {
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return nil
	}
	if obj := pass.TypesInfo.ObjectOf(id); obj != nil {
		if _, isVar := obj.(*types.Var); isVar {
			return obj
		}
	}
	return nil
}

// passesT reports a call with a *testing.T argument, the shape of a
// mock constructor that calls Test itself.
func passesT(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok {
		return false
	}
	for _, arg := range call.Args {
		if isTestingT(pass.TypesInfo.TypeOf(arg)) {
			return true
		}
	}
	return false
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
