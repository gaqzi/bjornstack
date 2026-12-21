package analyzer

import (
	"go/ast"
	"go/types"
)

// closeTarget returns x from a deferred `x.Close()` or from a deferred
// func literal whose only statement is `x.Close()` or `_ = x.Close()`.
func closeTarget(d *ast.DeferStmt) (ast.Expr, bool) {
	call := d.Call
	if lit, ok := call.Fun.(*ast.FuncLit); ok {
		inner, ok := soleCall(lit.Body)
		if !ok || len(call.Args) != 0 {
			return nil, false
		}
		call = inner
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Close" || len(call.Args) != 0 {
		return nil, false
	}
	return sel.X, true
}

// soleCall returns the call that is the only statement of body, bare or
// assigned to the blank identifier.
func soleCall(body *ast.BlockStmt) (*ast.CallExpr, bool) {
	if len(body.List) != 1 {
		return nil, false
	}
	switch s := body.List[0].(type) {
	case *ast.ExprStmt:
		call, ok := s.X.(*ast.CallExpr)
		return call, ok
	case *ast.AssignStmt:
		if len(s.Lhs) != 1 || len(s.Rhs) != 1 || !isBlank(s.Lhs[0]) {
			return nil, false
		}
		call, ok := s.Rhs[0].(*ast.CallExpr)
		return call, ok
	}
	return nil, false
}

func isBlank(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "_"
}

// rootIdent returns the identifier an expression is rooted at, through
// selectors, indexes, dereferences and parentheses, or nil.
func rootIdent(e ast.Expr) *ast.Ident {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		default:
			return nil
		}
	}
}

// escape follows a closed variable through the body of one helper.
type escape struct {
	info    *types.Info
	body    *ast.BlockStmt
	tainted map[types.Object]bool
	closed  types.Object
}

// closedValueLeaves reports whether the value closed by a deferred
// Close, or a value built from it, leaves the helper body. A close
// whose target is not rooted at a variable declared in the body counts
// as leaving.
func closedValueLeaves(info *types.Info, body *ast.BlockStmt, x ast.Expr) bool {
	root := rootIdent(x)
	if root == nil {
		return true
	}
	e := &escape{info: info, body: body, tainted: map[types.Object]bool{}}
	obj := info.ObjectOf(root)
	if obj == nil || !e.isLocal(obj) {
		return true
	}
	e.closed = obj
	e.tainted[obj] = true
	for e.spread() {
	}
	return e.leaves()
}

func (e *escape) isLocal(obj types.Object) bool {
	if _, ok := obj.(*types.Var); !ok {
		return false
	}
	return obj.Pos() >= e.body.Pos() && obj.Pos() < e.body.End()
}

// spread taints the local variables that receive a carrying value and
// reports whether it tainted a new one.
func (e *escape) spread() bool {
	grew := false
	e.eachFlow(func(target ast.Expr) {
		root := rootIdent(target)
		if root == nil || isBlank(root) {
			return
		}
		obj := e.info.ObjectOf(root)
		if obj != nil && e.isLocal(obj) && !e.tainted[obj] {
			e.tainted[obj] = true
			grew = true
		}
	})
	return grew
}

// leaves reports whether a carrying value is returned or assigned to a
// target that is not a local variable.
func (e *escape) leaves() bool {
	found := false
	ast.Inspect(e.body, func(n ast.Node) bool {
		if ret, ok := n.(*ast.ReturnStmt); ok {
			for _, r := range ret.Results {
				found = found || e.carries(r)
			}
		}
		return !found
	})
	e.eachFlow(func(target ast.Expr) {
		root := rootIdent(target)
		if root == nil {
			found = true
			return
		}
		if isBlank(root) {
			return
		}
		obj := e.info.ObjectOf(root)
		if obj == nil || !e.isLocal(obj) {
			found = true
		}
	})
	return found
}

// eachFlow calls f with every assignment target that receives a
// carrying value.
func (e *escape) eachFlow(f func(target ast.Expr)) {
	ast.Inspect(e.body, func(n ast.Node) bool {
		lhs, rhs := assignment(n)
		switch {
		case len(lhs) == len(rhs):
			for i := range lhs {
				if e.carries(rhs[i]) {
					f(lhs[i])
				}
			}
		case len(rhs) == 1 && e.carries(rhs[0]):
			for _, l := range lhs {
				if e.tupleReceives(l) {
					f(l)
				}
			}
		}
		return true
	})
}

// assignment returns the targets and values of an assignment or a var
// declaration, or nil.
func assignment(n ast.Node) (lhs, rhs []ast.Expr) {
	switch n := n.(type) {
	case *ast.AssignStmt:
		return n.Lhs, n.Rhs
	case *ast.ValueSpec:
		for _, name := range n.Names {
			lhs = append(lhs, name)
		}
		return lhs, n.Values
	}
	return nil, nil
}

// tupleReceives reports whether target takes a part of a multi-value
// expression that can hold what the expression carries.
func (e *escape) tupleReceives(target ast.Expr) bool {
	t := e.info.TypeOf(target)
	return t != nil && holdsReference(t)
}

// carries reports whether the value of expr is, or is built from, a
// tainted variable.
func (e *escape) carries(expr ast.Expr) bool {
	switch x := expr.(type) {
	case *ast.Ident:
		obj := e.info.ObjectOf(x)
		return obj != nil && e.tainted[obj]
	case *ast.ParenExpr:
		return e.carries(x.X)
	case *ast.StarExpr:
		return e.carries(x.X)
	case *ast.TypeAssertExpr:
		return e.carries(x.X)
	case *ast.UnaryExpr:
		return x.Op.String() == "&" && e.carries(x.X)
	case *ast.CompositeLit:
		return e.elementCarries(x)
	case *ast.SelectorExpr:
		return e.carries(x.X) && e.partCarries(x.X, x)
	case *ast.IndexExpr:
		return e.carries(x.X) && e.partCarries(x.X, x)
	case *ast.CallExpr:
		return e.callCarries(x)
	}
	return false
}

func (e *escape) elementCarries(lit *ast.CompositeLit) bool {
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			elt = kv.Value
		}
		if e.carries(elt) {
			return true
		}
	}
	return false
}

// partCarries reports whether a part of a carrying base carries. Any
// field read off the closed variable does when it is a *httptest.Server,
// whose fields (the URL, the client) outlive the close as the way to
// reach it. Any other part carries when its type can hold a reference.
func (e *escape) partCarries(base, part ast.Expr) bool {
	if isPlainChain(base) && e.info.ObjectOf(rootIdent(base)) == e.closed && isTestServer(e.closed.Type()) {
		return true
	}
	t := e.info.TypeOf(part)
	return t != nil && holdsReference(t)
}

// isTestServer reports whether t is *net/http/httptest.Server.
func isTestServer(t types.Type) bool {
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Name() == "Server" && obj.Pkg() != nil && obj.Pkg().Path() == "net/http/httptest"
}

// callCarries reports whether a call with a carrying receiver or
// argument returns something that can hold a reference.
func (e *escape) callCarries(call *ast.CallExpr) bool {
	carrying := false
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		carrying = e.carries(sel.X)
	}
	for _, arg := range call.Args {
		carrying = carrying || e.carries(arg)
	}
	if !carrying {
		return false
	}
	t := e.info.TypeOf(call)
	if tuple, ok := t.(*types.Tuple); ok {
		for v := range tuple.Variables() {
			if holdsReference(v.Type()) {
				return true
			}
		}
		return false
	}
	return t != nil && holdsReference(t)
}

func isPlainChain(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return isPlainChain(x.X)
	}
	return false
}

// holdsReference reports whether a value of type t can hold another
// value: a pointer, interface, struct, func or channel, but not the
// error interface.
func holdsReference(t types.Type) bool {
	if types.Identical(t, types.Universe.Lookup("error").Type()) {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Interface, *types.Struct, *types.Signature, *types.Chan:
		return true
	}
	return false
}
