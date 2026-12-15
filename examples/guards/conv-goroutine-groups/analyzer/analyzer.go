// Package analyzer reports goroutines that do not start from a group
// whose Wait is called.
//
// Convention v-goroutine-groups (docs/guards/go-catalog.md,
// "Conventions that unlock guards"): no bare go statement; a goroutine
// starts from a sync.WaitGroup (wg.Go) or an errgroup.Group, whose Wait
// the starting function or the owning type's Close calls. It makes the
// wait half of languages/go.md goroutines (heading "Go style")
// checkable.
package analyzer

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer reports go statements, and Go or TryGo calls on a group
// with no Wait on the same group in the same function or in a Close
// method of the type whose field holds the group.
var Analyzer = &analysis.Analyzer{
	Name: "goroutinegroups",
	Doc:  "reports bare go statements and group Go calls with no Wait (v-goroutine-groups, languages/go.md goroutines)",
	Run:  run,
}

// groupMethods maps a group type to the methods that start a
// goroutine on it.
var groupMethods = map[string]map[string]bool{
	"sync.WaitGroup":                  {"Go": true},
	"golang.org/x/sync/errgroup.Group": {"Go": true, "TryGo": true},
}

type goCall struct {
	call  *ast.CallExpr
	group types.Object
	field *types.Named // the type holding the group, when it is a field
}

func run(pass *analysis.Pass) (any, error) {
	waitsIn := map[*ast.FuncDecl]map[types.Object]bool{}
	closeWaits := map[*types.TypeName]map[types.Object]bool{}
	var starts []struct {
		fn *ast.FuncDecl
		goCall
	}

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			waits := map[types.Object]bool{}
			waitsIn[fn] = waits
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.GoStmt:
					pass.Reportf(n.Pos(), "bare go statement: start the goroutine with a sync.WaitGroup or errgroup.Group Go and Wait for it (v-goroutine-groups)")
				case *ast.CallExpr:
					method, g, ok := groupCall(pass, n)
					if !ok {
						return true
					}
					switch {
					case method == "Wait":
						waits[g.group] = true
					case g.group != nil:
						starts = append(starts, struct {
							fn *ast.FuncDecl
							goCall
						}{fn, g})
					default:
						pass.Reportf(n.Pos(), "%s on a group this function cannot name: hold the group in a variable or field and Wait for it (v-goroutine-groups)", method)
					}
				}
				return true
			})
			if holder := closeHolder(pass, fn); holder != nil {
				closeWaits[holder] = waits
			}
		}
	}

	for _, s := range starts {
		if waitsIn[s.fn][s.group] {
			continue
		}
		if s.field != nil && closeWaits[s.field.Obj()][s.group] {
			continue
		}
		pass.Reportf(s.call.Pos(), "goroutine started on %s with no %s.Wait in this function or in its owner's Close (v-goroutine-groups)", s.group.Name(), s.group.Name())
	}
	return nil, nil
}

// groupCall reports a call to Wait, Go or TryGo on a sync.WaitGroup or
// errgroup.Group, and the variable or field that holds the group. The
// group is nil when the receiver is neither.
func groupCall(pass *analysis.Pass, call *ast.CallExpr) (string, goCall, bool) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok {
		return "", goCall{}, false
	}
	recv := fn.Type().(*types.Signature).Recv()
	if recv == nil {
		return "", goCall{}, false
	}
	methods, ok := groupMethods[typeName(recv.Type())]
	if !ok || (fn.Name() != "Wait" && !methods[fn.Name()]) {
		return "", goCall{}, false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", goCall{}, false
	}
	return fn.Name(), holder(pass, sel.X, call), true
}

// holder names the variable or field an expression reads the group
// from: wg, &wg, s.wg.
func holder(pass *analysis.Pass, e ast.Expr, call *ast.CallExpr) goCall {
	e = ast.Unparen(e)
	if u, ok := e.(*ast.UnaryExpr); ok {
		e = ast.Unparen(u.X)
	}
	switch e := e.(type) {
	case *ast.Ident:
		return goCall{call: call, group: pass.TypesInfo.Uses[e]}
	case *ast.SelectorExpr:
		sel, ok := pass.TypesInfo.Selections[e]
		if !ok || sel.Kind() != types.FieldVal {
			return goCall{call: call, group: pass.TypesInfo.Uses[e.Sel]}
		}
		named, _ := deref(sel.Recv()).(*types.Named)
		return goCall{call: call, group: sel.Obj(), field: named}
	}
	return goCall{call: call}
}

// closeHolder returns the type whose Close method fn is.
func closeHolder(pass *analysis.Pass, fn *ast.FuncDecl) *types.TypeName {
	if fn.Recv == nil || fn.Name.Name != "Close" {
		return nil
	}
	named, ok := deref(pass.TypesInfo.TypeOf(fn.Recv.List[0].Type)).(*types.Named)
	if !ok {
		return nil
	}
	return named.Obj()
}

func deref(t types.Type) types.Type {
	if p, ok := t.(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

func typeName(t types.Type) string {
	named, ok := deref(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return ""
	}
	return named.Obj().Pkg().Path() + "." + named.Obj().Name()
}
