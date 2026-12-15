// Package analyzer reports test code that writes files outside
// t.TempDir() and t.ArtifactDir().
//
// Rule: languages/go.md test-artifacts (heading "Tooling"), under
// convention v-test-writes in docs/guards/go-catalog.md ("Conventions
// that unlock guards"), catalog row c-test-artifacts. A test writes
// files only under t.TempDir() or t.ArtifactDir(), so an inspection
// file never lands at an ad-hoc path or in the repository.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer is the testwrites check.
var Analyzer = &analysis.Analyzer{
	Name: "testwrites",
	Doc:  "reports file writes in tests whose path does not come from t.TempDir() or t.ArtifactDir() (languages/go.md test-artifacts)",
	Run:  run,
}

// nolint is honoured on the reported line, so a golden helper's
// -update write can opt out when the analyzer runs on its own; under
// golangci-lint its own nolint handling applies.
const nolint = "//nolint:testwrites"

// writers maps an os function that writes to the index of its path
// argument.
var writers = map[string]int{
	"WriteFile": 0,
	"Create":    0,
	"OpenFile":  0,
	"MkdirAll":  0,
}

const writeFlags = os.O_WRONLY | os.O_RDWR | os.O_CREATE | os.O_APPEND | os.O_TRUNC

func run(pass *analysis.Pass) (any, error) {
	var testFiles []*ast.File
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			testFiles = append(testFiles, file)
		}
	}
	dirs := scopedVars(pass, testFiles)
	for _, file := range testFiles {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, ok := osFunc(pass, call.Fun)
			if !ok {
				return true
			}
			idx, ok := writers[name]
			if !ok || idx >= len(call.Args) {
				return true
			}
			if name == "OpenFile" && len(call.Args) > 1 && !mayWrite(pass, call.Args[1]) {
				return true
			}
			if isScoped(pass, dirs, call.Args[idx]) || hasNolint(pass, file, call.Pos()) {
				return true
			}
			pass.Reportf(call.Pos(), "os.%s in a test writes to a path not under t.TempDir() or t.ArtifactDir() (c-test-artifacts, languages/go.md test-artifacts)", name)
			return true
		})
	}
	return nil, nil
}

// scopedVars returns the variables in files whose every assignment is
// a scoped path, found by iterating until no variable changes.
func scopedVars(pass *analysis.Pass, files []*ast.File) map[types.Object]bool {
	assigned := map[types.Object][]ast.Expr{}
	record := func(id *ast.Ident, value ast.Expr) {
		obj := pass.TypesInfo.ObjectOf(id)
		if v, ok := obj.(*types.Var); ok && !v.IsField() {
			assigned[obj] = append(assigned[obj], value)
		}
	}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				if len(n.Lhs) != len(n.Rhs) {
					for _, lhs := range n.Lhs {
						if id, ok := lhs.(*ast.Ident); ok {
							record(id, nil)
						}
					}
					return true
				}
				for i, lhs := range n.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						record(id, n.Rhs[i])
					}
				}
			case *ast.ValueSpec:
				for i, id := range n.Names {
					var value ast.Expr
					if i < len(n.Values) {
						value = n.Values[i]
					}
					record(id, value)
				}
			}
			return true
		})
	}
	scoped := map[types.Object]bool{}
	for changed := true; changed; {
		changed = false
		for obj, values := range assigned {
			if scoped[obj] {
				continue
			}
			all := true
			for _, v := range values {
				if v == nil || !isScoped(pass, scoped, v) {
					all = false
					break
				}
			}
			if all {
				scoped[obj] = true
				changed = true
			}
		}
	}
	return scoped
}

// isScoped reports whether expr is t.TempDir(), t.ArtifactDir(), a
// variable holding one, filepath.Join or path.Join whose first argument
// is one, or a string concatenation that starts with one.
func isScoped(pass *analysis.Pass, scoped map[types.Object]bool, expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return scoped[pass.TypesInfo.ObjectOf(e)]
	case *ast.BinaryExpr:
		return e.Op == token.ADD && isScoped(pass, scoped, e.X)
	case *ast.CallExpr:
		if isTestingDir(pass, e.Fun) {
			return true
		}
		if isJoin(pass, e.Fun) && len(e.Args) > 0 {
			return isScoped(pass, scoped, e.Args[0])
		}
	}
	return false
}

// isTestingDir reports whether fun is the TempDir or ArtifactDir method
// of a testing type (T, B, F or TB).
func isTestingDir(pass *analysis.Pass, fun ast.Expr) bool {
	sel, ok := ast.Unparen(fun).(*ast.SelectorExpr)
	if !ok || (sel.Sel.Name != "TempDir" && sel.Sel.Name != "ArtifactDir") {
		return false
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == "testing"
}

func isJoin(pass *analysis.Pass, fun ast.Expr) bool {
	fn := calledFunc(pass, fun)
	if fn == nil || fn.Name() != "Join" || fn.Pkg() == nil {
		return false
	}
	path := fn.Pkg().Path()
	return path == "path/filepath" || path == "path"
}

func osFunc(pass *analysis.Pass, fun ast.Expr) (string, bool) {
	fn := calledFunc(pass, fun)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "os" {
		return "", false
	}
	if sig, ok := fn.Type().(*types.Signature); !ok || sig.Recv() != nil {
		return "", false
	}
	return fn.Name(), true
}

func calledFunc(pass *analysis.Pass, fun ast.Expr) *types.Func {
	var id *ast.Ident
	switch f := ast.Unparen(fun).(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
	default:
		return nil
	}
	fn, _ := pass.TypesInfo.Uses[id].(*types.Func)
	return fn
}

// mayWrite reports whether an os.OpenFile flag can write: a constant
// with a write bit set, or anything that is not a constant.
func mayWrite(pass *analysis.Pass, flag ast.Expr) bool {
	tv, ok := pass.TypesInfo.Types[flag]
	if !ok || tv.Value == nil {
		return true
	}
	v, ok := constant.Int64Val(tv.Value)
	return !ok || v&int64(writeFlags) != 0
}

func hasNolint(pass *analysis.Pass, file *ast.File, pos token.Pos) bool {
	line := pass.Fset.Position(pos).Line
	for _, group := range file.Comments {
		for _, c := range group.List {
			if pass.Fset.Position(c.Pos()).Line == line && strings.HasPrefix(c.Text, nolint) {
				return true
			}
		}
	}
	return false
}
