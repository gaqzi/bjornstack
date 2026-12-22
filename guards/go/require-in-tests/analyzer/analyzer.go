// Package analyzer reports testify's assert in test code and stopping
// assertions in test doubles.
//
// A function with a *testing.T parameter is test code. A func literal
// or a method of a type declared in a test file is test code too, until
// it escapes: handed to a function declared outside the test files,
// started with go, or, for a type, converted to an interface type (see
// findEscapes). What escapes is a double, which the code under test may
// call on another goroutine.
//
// Rules: languages/go.md test-require (heading "Tooling"): assert with
// require, and use assert only when deliberately collecting
// independent failures; languages/go.md coord-doubles (heading "Unit
// tests and coordinators") and testify-traps (heading "Go pitfalls"):
// a double reports with assert or t.Errorf, never require or t.Fatal,
// since the code may call it on another goroutine.
package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	assertPkg  = "github.com/stretchr/testify/assert"
	requirePkg = "github.com/stretchr/testify/require"
)

// Analyzer reports, in _test.go files, assert calls in test code and
// require, t.Fatal and t.FailNow calls in test doubles.
var Analyzer = &analysis.Analyzer{
	Name: "requireintests",
	Doc:  "reports assert in test code and require or t.Fatal in test doubles (languages/go.md test-require, coord-doubles)",
	Run:  run,
}

// scope says whose code a function body is.
type scope int

const (
	// testCode is a function that takes a *testing.T, B or F: a test, a
	// subtest, an assertion function or a helper; a func literal passed
	// straight to testing's Cleanup; or a func literal or method that
	// the test's own code calls and that escapes nowhere. It asserts
	// with require.
	testCode scope = iota
	// doubleCode is a func literal or a method of a type in a test file
	// that escapes (see escapes): the code under test may call it on
	// another goroutine, so it must not stop the test.
	doubleCode
)

// escapes is what the test files let out of the test's own goroutine.
type escapes struct {
	lits    map[*ast.FuncLit]bool
	methods map[*types.Func]bool
	types   map[*types.TypeName]bool
}

func run(pass *analysis.Pass) (any, error) {
	files := testFiles(pass)
	esc := findEscapes(pass, files)
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if s, ok := declScope(pass, fn, esc); ok {
				check(pass, fn.Body, s, esc)
			}
		}
	}
	return nil, nil
}

func testFiles(pass *analysis.Pass) []*ast.File {
	var files []*ast.File
	for _, file := range pass.Files {
		if inTestFile(pass, file.Pos()) {
			files = append(files, file)
		}
	}
	return files
}

func inTestFile(pass *analysis.Pass, pos token.Pos) bool {
	f := pass.Fset.File(pos)
	return f != nil && strings.HasSuffix(f.Name(), "_test.go")
}

// findEscapes collects what the test files hand to code outside them.
// An argument of a call to a function declared outside the test files
// escapes, except for testing's Cleanup. A func literal, a variable
// or a method value escapes itself; a variable that holds func literals
// or method values (assigned directly, or in a composite literal, or
// aliased by a range loop over it) lets them escape with it. A func
// literal, variable or method started with go escapes too.
//
// A type escapes when a value of it, concrete and named (T or *T), is
// converted to an interface type, the empty one included, because the
// code that receives the interface may call its methods anywhere. The
// conversions looked at, in test files, are the implicit ones at: an
// argument of a call to a function declared outside the test files; an
// explicit conversion; a composite literal field, element, key or
// value; a var declared with an interface type; an assignment to an
// interface-typed left side; a return statement. An argument of a
// function declared in a test file does not count: the analyzer cannot
// see what that function does with it. An embedded field's type escapes
// with its outer type, since its methods are promoted.
func findEscapes(pass *analysis.Pass, files []*ast.File) *escapes {
	esc := &escapes{
		lits:    map[*ast.FuncLit]bool{},
		methods: map[*types.Func]bool{},
		types:   map[*types.TypeName]bool{},
	}
	vars := map[types.Object]bool{}
	held := map[types.Object]*holding{}
	aliases := map[types.Object]types.Object{}

	var mark func(e ast.Expr)
	mark = func(e ast.Expr) {
		switch e := unwrap(pass, e).(type) {
		case *ast.FuncLit:
			esc.lits[e] = true
		case *ast.Ident:
			if v, ok := pass.TypesInfo.ObjectOf(e).(*types.Var); ok {
				vars[v] = true
			}
		case *ast.IndexExpr:
			mark(e.X)
		case *ast.SelectorExpr:
			if m := methodValue(pass, e); m != nil {
				esc.methods[m] = true
			}
		}
	}
	assign := func(name ast.Expr, value ast.Expr) {
		id, ok := name.(*ast.Ident)
		if !ok {
			return
		}
		v := pass.TypesInfo.ObjectOf(id)
		if v == nil {
			return
		}
		h := holdingOf(pass, value)
		if h == nil {
			return
		}
		if held[v] == nil {
			held[v] = &holding{}
		}
		held[v].lits = append(held[v].lits, h.lits...)
		held[v].methods = append(held[v].methods, h.methods...)
	}
	convert := func(src ast.Expr, dst types.Type) {
		if isInterfaceType(dst) {
			markType(pass, esc, src)
		}
	}

	var stack []ast.Node
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, n)
			switch n := n.(type) {
			case *ast.AssignStmt:
				if len(n.Lhs) == len(n.Rhs) {
					for i := range n.Lhs {
						assign(n.Lhs[i], n.Rhs[i])
						convert(n.Rhs[i], pass.TypesInfo.TypeOf(n.Lhs[i]))
					}
				}
			case *ast.ValueSpec:
				if len(n.Names) == len(n.Values) {
					for i := range n.Names {
						assign(n.Names[i], n.Values[i])
					}
				}
				if n.Type != nil {
					for _, value := range n.Values {
						convert(value, pass.TypesInfo.TypeOf(n.Type))
					}
				}
			case *ast.RangeStmt:
				id, ok := n.Value.(*ast.Ident)
				base := rootVar(pass, n.X)
				if ok && base != nil {
					if v := pass.TypesInfo.ObjectOf(id); v != nil {
						aliases[v] = base
					}
				}
			case *ast.CompositeLit:
				compositeConversions(pass, n, convert)
			case *ast.ReturnStmt:
				if results := enclosingResults(pass, stack); results != nil && results.Len() == len(n.Results) {
					for i, result := range n.Results {
						convert(result, results.At(i).Type())
					}
				}
			case *ast.GoStmt:
				mark(n.Call.Fun)
			case *ast.CallExpr:
				if pass.TypesInfo.Types[n.Fun].IsType() {
					if len(n.Args) == 1 {
						convert(n.Args[0], pass.TypesInfo.TypeOf(n.Fun))
					}
					return true
				}
				fn, ok := typeutil.Callee(pass.TypesInfo, n).(*types.Func)
				if !ok || inTestFile(pass, fn.Pos()) || isTestingCleanup(fn) {
					return true
				}
				params := fn.Type().(*types.Signature).Params()
				for i, arg := range n.Args {
					mark(arg)
					convert(arg, paramType(params, i))
				}
			}
			return true
		})
	}
	for changed := true; changed; {
		changed = false
		for v, base := range aliases {
			if vars[v] && !vars[base] {
				vars[base] = true
				changed = true
			}
		}
	}
	for v, h := range held {
		if !vars[v] {
			continue
		}
		for _, lit := range h.lits {
			esc.lits[lit] = true
		}
		for _, m := range h.methods {
			esc.methods[m] = true
		}
	}
	return esc
}

// holding is what a variable's value carries that may run later: func
// literals and method values.
type holding struct {
	lits    []*ast.FuncLit
	methods []*types.Func
}

// holdingOf is what a value assigned to a variable carries: the func
// literal or method value itself, or, for a composite literal, those
// among its elements (one level, keyed values too). It is nil for
// anything else.
func holdingOf(pass *analysis.Pass, value ast.Expr) *holding {
	h := &holding{}
	add := func(e ast.Expr) {
		switch e := unwrap(pass, e).(type) {
		case *ast.FuncLit:
			h.lits = append(h.lits, e)
		case *ast.SelectorExpr:
			if m := methodValue(pass, e); m != nil {
				h.methods = append(h.methods, m)
			}
		}
	}
	if lit, ok := unwrap(pass, value).(*ast.CompositeLit); ok {
		for _, elt := range lit.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
			}
			add(elt)
		}
	} else {
		add(value)
	}
	if len(h.lits) == 0 && len(h.methods) == 0 {
		return nil
	}
	return h
}

// methodValue is the method a selector expression names as a value, or
// nil.
func methodValue(pass *analysis.Pass, e *ast.SelectorExpr) *types.Func {
	sel := pass.TypesInfo.Selections[e]
	if sel == nil || sel.Kind() != types.MethodVal {
		return nil
	}
	m, _ := sel.Obj().(*types.Func)
	return m
}

// rootVar is the variable an expression indexes or names, or nil.
func rootVar(pass *analysis.Pass, e ast.Expr) types.Object {
	for {
		switch x := unwrap(pass, e).(type) {
		case *ast.IndexExpr:
			e = x.X
		case *ast.Ident:
			if v, ok := pass.TypesInfo.ObjectOf(x).(*types.Var); ok {
				return v
			}
			return nil
		default:
			return nil
		}
	}
}

// compositeConversions calls convert for each element of a composite
// literal with the type that element is stored as.
func compositeConversions(pass *analysis.Pass, lit *ast.CompositeLit, convert func(ast.Expr, types.Type)) {
	typ := pass.TypesInfo.TypeOf(lit)
	if typ == nil {
		return
	}
	typ = typ.Underlying()
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem().Underlying()
	}
	for i, elt := range lit.Elts {
		kv, keyed := elt.(*ast.KeyValueExpr)
		value := elt
		if keyed {
			value = kv.Value
		}
		switch t := typ.(type) {
		case *types.Struct:
			if keyed {
				if key, ok := kv.Key.(*ast.Ident); ok {
					for j := range t.NumFields() {
						if t.Field(j).Name() == key.Name {
							convert(value, t.Field(j).Type())
						}
					}
				}
			} else if i < t.NumFields() {
				convert(value, t.Field(i).Type())
			}
		case *types.Slice:
			convert(value, t.Elem())
		case *types.Array:
			convert(value, t.Elem())
		case *types.Map:
			if keyed {
				convert(kv.Key, t.Key())
			}
			convert(value, t.Elem())
		}
	}
}

// enclosingResults is the result list of the innermost function
// declaration or literal on the stack, or nil.
func enclosingResults(pass *analysis.Pass, stack []ast.Node) *types.Tuple {
	for i := len(stack) - 1; i >= 0; i-- {
		var typ types.Type
		switch f := stack[i].(type) {
		case *ast.FuncLit:
			typ = pass.TypesInfo.TypeOf(f)
		case *ast.FuncDecl:
			if obj := pass.TypesInfo.Defs[f.Name]; obj != nil {
				typ = obj.Type()
			}
		default:
			continue
		}
		if sig, ok := typ.(*types.Signature); ok {
			return sig.Results()
		}
		return nil
	}
	return nil
}

// unwrap strips parentheses and type conversions, so that
// saveFunc(func...) is the literal inside.
func unwrap(pass *analysis.Pass, e ast.Expr) ast.Expr {
	for {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
		case *ast.CallExpr:
			if len(x.Args) != 1 || !pass.TypesInfo.Types[x.Fun].IsType() {
				return e
			}
			e = x.Args[0]
		default:
			return e
		}
	}
}

// paramType is the type the i'th argument is passed as, or nil.
func paramType(params *types.Tuple, i int) types.Type {
	n := params.Len()
	if n == 0 {
		return nil
	}
	last := params.At(n - 1).Type()
	if slice, ok := last.(*types.Slice); ok && i >= n-1 {
		return slice.Elem()
	}
	if i >= n {
		return nil
	}
	return params.At(i).Type()
}

// isInterfaceType reports whether typ is an interface type. A type
// parameter counts as one, since its constraint is an interface and the
// value passed for it says nothing about a concrete type.
func isInterfaceType(typ types.Type) bool {
	if typ == nil {
		return false
	}
	return types.IsInterface(typ)
}

// markType records the named type of e, through a pointer, as escaped,
// with the types embedded in it, whose methods it promotes. An
// expression that is itself an interface says nothing about a concrete
// type.
func markType(pass *analysis.Pass, esc *escapes, e ast.Expr) {
	markNamed(esc, pass.TypesInfo.TypeOf(e))
}

func markNamed(esc *escapes, typ types.Type) {
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	named, ok := typ.(*types.Named)
	if !ok || types.IsInterface(named) || esc.types[named.Obj()] {
		return
	}
	esc.types[named.Obj()] = true
	if st, ok := named.Underlying().(*types.Struct); ok {
		for i := range st.NumFields() {
			if st.Field(i).Embedded() {
				markNamed(esc, st.Field(i).Type())
			}
		}
	}
}

// declScope classifies a declared function. A method on a type with a
// T() method is a testify suite method, which is test code reached
// through s.T(); it is left alone, as are functions with no testing
// parameter that are not methods (TestMain takes *testing.M). Any
// other method is a double when its type or the method itself escapes,
// and test code otherwise: a fixture the test calls.
func declScope(pass *analysis.Pass, fn *ast.FuncDecl, esc *escapes) (scope, bool) {
	if takesTesting(pass, fn.Type) {
		return testCode, true
	}
	if fn.Recv == nil {
		return 0, false
	}
	recv := pass.TypesInfo.TypeOf(fn.Recv.List[0].Type)
	if hasTMethod(recv) {
		return 0, false
	}
	if m, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func); ok && esc.methods[m] {
		return doubleCode, true
	}
	if ptr, ok := recv.(*types.Pointer); ok {
		recv = ptr.Elem()
	}
	if named, ok := recv.(*types.Named); ok && esc.types[named.Obj()] {
		return doubleCode, true
	}
	return testCode, true
}

// check reports the calls in body. A func literal with a testing
// parameter, or one passed straight to testing's Cleanup, is test
// code; one that escapes is a double; any other takes the scope it is
// written in.
func check(pass *analysis.Pass, body *ast.BlockStmt, s scope, esc *escapes) {
	cleanups := map[*ast.FuncLit]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			inner := s
			switch {
			case cleanups[n] || takesTesting(pass, n.Type):
				inner = testCode
			case esc.lits[n]:
				inner = doubleCode
			}
			check(pass, n.Body, inner, esc)
			return false
		case *ast.CallExpr:
			markCleanupFuncs(pass, n, cleanups)
			report(pass, n, s)
		}
		return true
	})
}

// markCleanupFuncs records the func literals written directly as
// arguments of a testing Cleanup call: they are test code even when
// written inside a double, whose scope a literal with no testing
// parameter otherwise takes, since testing runs them on the test's own
// goroutine when it ends. Cleanup on other types, such as a pool, is
// not testing's.
func markCleanupFuncs(pass *analysis.Pass, call *ast.CallExpr, cleanups map[*ast.FuncLit]bool) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || !isTestingCleanup(fn) {
		return
	}
	for _, arg := range call.Args {
		if lit, ok := arg.(*ast.FuncLit); ok {
			cleanups[lit] = true
		}
	}
}

func isTestingCleanup(fn *types.Func) bool {
	return fn.Name() == "Cleanup" && fn.Pkg() != nil && fn.Pkg().Path() == "testing"
}

func report(pass *analysis.Pass, call *ast.CallExpr, s scope) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return
	}
	switch {
	case s == testCode && fn.Pkg().Path() == assertPkg && isAssertion(fn):
		pass.Reportf(call.Pos(), "assert.%s in test code: use require, or //nolint with the reason the failures are collected (test-require)", fn.Name())
	case s == doubleCode && stopsTest(fn) && !onCollectT(pass, call):
		pass.Reportf(call.Pos(), "%s outside the test's own code (a double, goroutine or Eventually condition): report with assert or t.Errorf (coord-doubles)", calleeName(fn))
	}
}

// isAssertion leaves out assert.New and the CollectT type's methods,
// which build or belong to the collecting machinery.
func isAssertion(fn *types.Func) bool {
	if fn.Name() == "New" {
		return false
	}
	recv := fn.Type().(*types.Signature).Recv()
	return recv == nil || !isNamed(recv.Type(), assertPkg, "CollectT")
}

// stopsTest reports require's assertions and testing's Fatal, Fatalf
// and FailNow, which end the goroutine they run on.
func stopsTest(fn *types.Func) bool {
	switch fn.Pkg().Path() {
	case requirePkg:
		return fn.Name() != "New"
	case "testing":
		switch fn.Name() {
		case "Fatal", "Fatalf", "FailNow":
			return true
		}
	}
	return false
}

// onCollectT accepts a require call whose first argument is an
// *assert.CollectT: inside EventuallyWithT, stopping the collecting
// goroutine is how testify means it to be used.
func onCollectT(pass *analysis.Pass, call *ast.CallExpr) bool {
	if len(call.Args) == 0 {
		return false
	}
	return isNamed(pass.TypesInfo.TypeOf(call.Args[0]), assertPkg, "CollectT")
}

func calleeName(fn *types.Func) string {
	if fn.Pkg().Path() == requirePkg {
		return "require." + fn.Name()
	}
	return "t." + fn.Name()
}

func takesTesting(pass *analysis.Pass, ft *ast.FuncType) bool {
	for _, field := range ft.Params.List {
		typ := pass.TypesInfo.TypeOf(field.Type)
		if isNamed(typ, "testing", "T") || isNamed(typ, "testing", "B") || isNamed(typ, "testing", "F") {
			return true
		}
	}
	return false
}

// isNamed reports whether typ is *pkg.name.
func isNamed(typ types.Type, pkg, name string) bool {
	ptr, ok := typ.(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == pkg && obj.Name() == name
}

// hasTMethod reports whether typ has a T() method, as a testify suite
// does.
func hasTMethod(typ types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(typ, true, nil, "T")
	_, ok := obj.(*types.Func)
	return ok
}
