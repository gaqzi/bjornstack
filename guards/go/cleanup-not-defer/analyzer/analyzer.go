// Package analyzer reports test setup helpers that tear down with
// defer instead of t.Cleanup.
//
// Rule: languages/go.md test-helper (heading "Unit tests and
// coordinators"). A setup helper registers its teardown with
// t.Cleanup, not defer: a deferred call runs when the helper returns,
// before the test has used what the helper set up.
package analyzer

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports a defer statement in the body of a top-level
// function in a _test.go file that is not a TestXxx function, takes a
// *testing.T, *testing.B or testing.TB, and calls Helper on it. A
// deferred Unlock or RUnlock is left alone, since releasing a lock
// when the helper returns is correct. A deferred Close, written
// `defer x.Close()` or `defer func() { _ = x.Close() }()`, is reported
// only when x, or a value built from it, leaves the helper: it is
// returned, assigned to a field, parameter or variable declared
// outside the helper, or put in a composite literal or call whose
// result leaves. A Close on a value only the helper uses runs at the
// right time.
var Analyzer = &analysis.Analyzer{
	Name: "cleanupnotdefer",
	Doc:  "reports defer in a test setup helper, which should register teardown with t.Cleanup (languages/go.md test-helper)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || isTestEntry(fn.Name.Name) {
				continue
			}
			t := testingParam(pass, fn)
			if t == nil || !callsHelper(pass, fn.Body, t) {
				continue
			}
			for _, d := range topLevelDefers(fn.Body) {
				if !isUnlock(d) && !closesOnlyLocal(pass, fn.Body, d) {
					pass.Reportf(d.Pos(), "defer in test helper %s runs when the helper returns, before the test uses what it set up: register teardown with %s.Cleanup (test-helper)", fn.Name.Name, t.Name())
				}
			}
		}
	}
	return nil, nil
}

func isTestEntry(name string) bool {
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// testingParam returns the first parameter of type *testing.T,
// *testing.B or testing.TB.
func testingParam(pass *analysis.Pass, fn *ast.FuncDecl) *types.Var {
	for _, field := range fn.Type.Params.List {
		for _, name := range field.Names {
			obj, ok := pass.TypesInfo.Defs[name].(*types.Var)
			if ok && isTestingType(obj.Type()) {
				return obj
			}
		}
	}
	return nil
}

func isTestingType(t types.Type) bool {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	if obj.Pkg() == nil || obj.Pkg().Path() != "testing" {
		return false
	}
	switch obj.Name() {
	case "T", "B", "TB":
		return true
	}
	return false
}

func callsHelper(pass *analysis.Pass, body *ast.BlockStmt, t *types.Var) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return !found
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Helper" {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && pass.TypesInfo.Uses[id] == t {
			found = true
		}
		return !found
	})
	return found
}

// topLevelDefers returns the defers that run when the helper itself
// returns, leaving out those inside function literals.
func topLevelDefers(body *ast.BlockStmt) []*ast.DeferStmt {
	var defers []*ast.DeferStmt
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeferStmt:
			defers = append(defers, n)
		}
		return true
	})
	return defers
}

func isUnlock(d *ast.DeferStmt) bool {
	sel, ok := d.Call.Fun.(*ast.SelectorExpr)
	return ok && (sel.Sel.Name == "Unlock" || sel.Sel.Name == "RUnlock")
}

// closesOnlyLocal reports whether d is a deferred Close of a value
// that does not leave the helper body.
func closesOnlyLocal(pass *analysis.Pass, body *ast.BlockStmt, d *ast.DeferStmt) bool {
	x, ok := closeTarget(d)
	return ok && !closedValueLeaves(pass.TypesInfo, body, x)
}
