// Package analyzer reports goroutines that do not start from a group
// whose Wait is called.
//
// Convention v-goroutine-groups (guards/go/catalog.md,
// "Conventions that unlock guards"): no bare go statement; a goroutine
// starts from a sync.WaitGroup (wg.Go) or an errgroup.Group, whose Wait
// the starting function or the owning type's Close calls. A go
// statement counted on a sync.WaitGroup is accepted too: it calls a
// func literal that defers wg.Done, wg.Add is called earlier in a
// function that contains the go statement, and wg is waited for as
// above. It makes the wait half of languages/go.md goroutines (heading
// "Go style") checkable.
package analyzer

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer reports Go or TryGo calls on a group with no Wait on the
// same group in the same function or in a Close method of the type
// whose field holds the group. It reports go statements, except one
// whose func literal defers Done on a sync.WaitGroup that is waited for
// in the same way and has an earlier Add in a function (literal or
// declaration) containing the go statement.
var Analyzer = &analysis.Analyzer{
	Name: "goroutinegroups",
	Doc:  "reports bare go statements and group Go calls with no Wait (v-goroutine-groups, languages/go.md goroutines)",
	Run:  run,
}

// groupMethods maps a group type to the methods the analyzer follows.
var groupMethods = map[string]map[string]bool{
	"sync.WaitGroup":                   {"Add": true, "Done": true, "Go": true, "Wait": true},
	"golang.org/x/sync/errgroup.Group": {"Go": true, "TryGo": true, "Wait": true},
}

type goCall struct {
	group types.Object
	field *types.Named // the type holding the group, when it is a field
}

// start is a goroutine that is reported unless one of its groups is
// waited for.
type start struct {
	fn      *ast.FuncDecl
	pos     token.Pos
	groups  []goCall
	finding string
}

func run(pass *analysis.Pass) (any, error) {
	waitsIn := map[*ast.FuncDecl]map[types.Object]bool{}
	closeWaits := map[*types.TypeName]map[types.Object]bool{}
	var starts []start

	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			waits := map[types.Object]bool{}
			waitsIn[fn] = waits
			// A go statement is inside the function around an earlier Add
			// when it starts before the position kept here for the group.
			addedUntil := map[types.Object]token.Pos{}
			ast.PreorderStack(fn.Body, []ast.Node{fn}, func(n ast.Node, stack []ast.Node) bool {
				switch n := n.(type) {
				case *ast.GoStmt:
					starts = append(starts, start{fn, n.Pos(), countedOn(pass, n, addedUntil),
						"bare go statement: start the goroutine with a sync.WaitGroup or errgroup.Group Go and Wait for it (v-goroutine-groups)"})
				case *ast.CallExpr:
					method, g, ok := groupCall(pass, n)
					if !ok {
						return true
					}
					switch {
					case method == "Wait":
						waits[g.group] = true
					case method == "Add":
						if g.group != nil {
							addedUntil[g.group] = max(addedUntil[g.group], innermostFunc(stack).End())
						}
					case method == "Done":
					case g.group != nil:
						name := g.group.Name()
						starts = append(starts, start{fn, n.Pos(), []goCall{g},
							fmt.Sprintf("goroutine started on %s with no %s.Wait in this function or in its owner's Close (v-goroutine-groups)", name, name)})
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
		waited := func(g goCall) bool {
			return waitsIn[s.fn][g.group] || g.field != nil && closeWaits[g.field.Obj()][g.group]
		}
		if !slices.ContainsFunc(s.groups, waited) {
			pass.Reportf(s.pos, "%s", s.finding)
		}
	}
	return nil, nil
}

// innermostFunc returns the last func literal or declaration in stack,
// which starts with a declaration.
func innermostFunc(stack []ast.Node) ast.Node {
	for i := len(stack) - 1; i > 0; i-- {
		if lit, ok := stack[i].(*ast.FuncLit); ok {
			return lit
		}
	}
	return stack[0]
}

// countedOn returns the groups a go statement is counted on: those the
// func literal it calls defers Done on and addedUntil reaches past the
// statement.
func countedOn(pass *analysis.Pass, stmt *ast.GoStmt, addedUntil map[types.Object]token.Pos) []goCall {
	lit, ok := ast.Unparen(stmt.Call.Fun).(*ast.FuncLit)
	if !ok {
		return nil
	}
	var groups []goCall
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.DeferStmt:
			if method, g, _ := groupCall(pass, n.Call); method == "Done" && stmt.Pos() < addedUntil[g.group] {
				groups = append(groups, g)
			}
		}
		return true
	})
	return groups
}

// groupCall reports a call to a followed method of a sync.WaitGroup or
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
	if !groupMethods[typeName(recv.Type())][fn.Name()] {
		return "", goCall{}, false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", goCall{}, false
	}
	return fn.Name(), holder(pass, sel.X), true
}

// holder names the variable or field an expression reads the group
// from: wg, &wg, s.wg.
func holder(pass *analysis.Pass, e ast.Expr) goCall {
	e = ast.Unparen(e)
	if u, ok := e.(*ast.UnaryExpr); ok {
		e = ast.Unparen(u.X)
	}
	switch e := e.(type) {
	case *ast.Ident:
		return goCall{group: pass.TypesInfo.Uses[e]}
	case *ast.SelectorExpr:
		sel, ok := pass.TypesInfo.Selections[e]
		if !ok || sel.Kind() != types.FieldVal {
			return goCall{group: pass.TypesInfo.Uses[e.Sel]}
		}
		named, _ := deref(sel.Recv()).(*types.Named)
		return goCall{group: sel.Obj(), field: named}
	}
	return goCall{}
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
