// Package analyzer reports test code that writes files outside
// t.TempDir() and t.ArtifactDir().
//
// A path passes when the analyzer can show that every value it can take
// is at or below a directory from one of those two. It follows variables,
// struct fields, parameters and results of test-file functions,
// parameters of func literals that are only called, filepath.Join and
// path.Join, filepath.Dir and path.Dir, filepath.EvalSymlinks and string
// concatenation. Anything else is reported.
//
// Rule: languages/go.md test-artifacts (heading "Tooling"), under
// convention v-test-writes in guards/go/catalog.md ("Conventions
// that unlock guards"), catalog row c-test-artifacts. A test writes
// files only under t.TempDir() or t.ArtifactDir(), so an inspection
// file never lands at an ad-hoc path or in the repository.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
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

// writers maps an os function that writes to the index of its path
// argument.
var writers = map[string]int{
	"WriteFile": 0,
	"Create":    0,
	"OpenFile":  0,
	"MkdirAll":  0,
}

const writeFlags = os.O_WRONLY | os.O_RDWR | os.O_CREATE | os.O_APPEND | os.O_TRUNC

// A depth is the number of levels a path is at least below the test's
// directory, or one of these.
const (
	// outside marks a path that may not be under the test's directory.
	outside = -1
	// unknown marks a value no source has given a depth yet.
	unknown = math.MaxInt
)

// A key names one value: a variable, field or parameter (result 0), or
// one result of a function.
type key struct {
	obj    types.Object
	result int
}

// A source is an expression that supplies a value, and which of the
// expression's results it supplies. A nil expression is a source the
// analyzer cannot follow.
type source struct {
	expr   ast.Expr
	result int
}

func run(pass *analysis.Pass) (any, error) {
	var testFiles []*ast.File
	for _, file := range pass.Files {
		if inTestFile(pass, file.Pos()) {
			testFiles = append(testFiles, file)
		}
	}
	paths := solve(pass, collectSources(pass, testFiles))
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
			if paths.depth(source{expr: call.Args[idx]}) != outside {
				return true
			}
			pass.Reportf(call.Pos(), "os.%s in a test writes to a path not under t.TempDir() or t.ArtifactDir() (c-test-artifacts, languages/go.md test-artifacts)", name)
			return true
		})
	}
	return nil, nil
}

// pathDepths holds the depth of every value that has a source.
type pathDepths struct {
	pass *analysis.Pass
	of   map[key]int
}

// solve gives every key the lowest depth among its sources. All keys
// start unknown, so values that only feed each other take their depth
// from the sources outside the loop; a key that is still unknown then has
// no source but itself and is outside.
func solve(pass *analysis.Pass, sources map[key][]source) pathDepths {
	paths := pathDepths{pass: pass, of: map[key]int{}}
	for k := range sources {
		paths.of[k] = unknown
	}
	paths.lower(sources)
	for k, depth := range paths.of {
		if depth == unknown {
			paths.of[k] = outside
		}
	}
	paths.lower(sources)
	return paths
}

// lower lowers each key to its sources' depths until none changes.
func (p pathDepths) lower(sources map[key][]source) {
	for changed := true; changed; {
		changed = false
		for k, values := range sources {
			for _, v := range values {
				if depth := p.depth(v); depth < p.of[k] {
					p.of[k] = depth
					changed = true
				}
			}
		}
	}
}

// depth returns the depth of the value src supplies.
func (p pathDepths) depth(src source) int {
	switch e := ast.Unparen(src.expr).(type) {
	case *ast.Ident, *ast.SelectorExpr:
		return p.lookup(p.pass.TypesInfo.ObjectOf(lastIdent(e)), 0)
	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			return p.concatDepth(e)
		}
	case *ast.CallExpr:
		return p.callDepth(e, src.result)
	}
	return outside
}

func (p pathDepths) lookup(obj types.Object, result int) int {
	if depth, ok := p.of[key{origin(obj), result}]; ok {
		return depth
	}
	return outside
}

// callDepth returns the depth of one result of a call.
func (p pathDepths) callDepth(call *ast.CallExpr, result int) int {
	if isTestingDir(p.pass, call.Fun) {
		return 0
	}
	fn := calledFunc(p.pass, call.Fun)
	if fn == nil {
		return outside
	}
	if len(call.Args) > 0 {
		switch {
		case isPathFunc(fn, "Join"):
			return p.joinDepth(call.Args)
		case isPathFunc(fn, "Dir"):
			return descend(p.depth(source{expr: call.Args[0]}), -1)
		case isPathFunc(fn, "EvalSymlinks") && result == 0:
			return p.depth(source{expr: call.Args[0]})
		}
	}
	return p.lookup(fn, result)
}

// joinDepth returns the depth of a Join of elems. An element that is not
// a constant counts as one level down.
func (p pathDepths) joinDepth(elems []ast.Expr) int {
	depth := p.depth(source{expr: elems[0]})
	for _, elem := range elems[1:] {
		if text, ok := constantString(p.pass, elem); ok {
			depth = walk(depth, text, false)
		} else {
			depth = descend(depth, 1)
		}
	}
	return depth
}

// concatDepth returns the depth of a string concatenation. The first
// operand gives the depth; what follows adds levels only after a "/".
func (p pathDepths) concatDepth(expr *ast.BinaryExpr) int {
	operands := addends(expr)
	depth := p.depth(source{expr: operands[0]})
	text, afterSlash := "", false
	walkText := func() {
		depth = walk(depth, text, !afterSlash)
		if text != "" {
			afterSlash = strings.HasSuffix(text, "/")
		}
		text = ""
	}
	for _, operand := range operands[1:] {
		if constText, ok := constantString(p.pass, operand); ok {
			text += constText
			continue
		}
		walkText()
		if afterSlash {
			depth = descend(depth, 1)
		}
		afterSlash = false
	}
	walkText()
	return depth
}

// addends returns the operands of a + chain from left to right.
func addends(expr ast.Expr) []ast.Expr {
	if b, ok := ast.Unparen(expr).(*ast.BinaryExpr); ok && b.Op == token.ADD {
		return append(addends(b.X), addends(b.Y)...)
	}
	return []ast.Expr{expr}
}

// walk returns the depth after following text from depth. With merges,
// the first name in text extends the name before it and adds no level,
// though ".." still counts as climbing.
func walk(depth int, text string, merges bool) int {
	for i, name := range strings.Split(text, "/") {
		switch {
		case name == "..":
			depth = descend(depth, -1)
		case name == "" || name == "." || (i == 0 && merges):
		default:
			depth = descend(depth, 1)
		}
	}
	return depth
}

// descend moves depth by levels; a negative number climbs. A path that
// climbs above the test's directory is outside.
func descend(depth, levels int) int {
	switch {
	case depth == outside || depth == unknown:
		return depth
	case depth+levels < 0:
		return outside
	}
	return depth + levels
}

func constantString(pass *analysis.Pass, expr ast.Expr) (string, bool) {
	tv, ok := pass.TypesInfo.Types[expr]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(tv.Value), true
}

// sourceSet records, per key, the sources of its value, and which
// variable or field holds each func literal.
type sourceSet struct {
	pass     *analysis.Pass
	sources  map[key][]source
	testFunc map[*types.Func]bool
	holders  map[*ast.FuncLit]types.Object
}

func (s sourceSet) add(obj types.Object, result int, value source) {
	k := key{origin(obj), result}
	s.sources[k] = append(s.sources[k], value)
}

// assign records a source given by an assignment, a var spec or a
// composite literal.
func (s sourceSet) assign(v *types.Var, value source) {
	s.add(v, 0, value)
	if lit, ok := ast.Unparen(value.expr).(*ast.FuncLit); ok && inTestFile(s.pass, v.Pos()) {
		s.holders[lit] = v.Origin()
	}
}

// addVar records a source for a variable that is not a field.
func (s sourceSet) addVar(id *ast.Ident, value source) {
	if v, ok := s.pass.TypesInfo.ObjectOf(id).(*types.Var); ok && !v.IsField() {
		s.assign(v, value)
	}
}

// addField records a source for a struct field declared in a test file.
func (s sourceSet) addField(obj types.Object, value source) {
	v, ok := obj.(*types.Var)
	if !ok || !v.IsField() || !inTestFile(s.pass, v.Pos()) {
		return
	}
	s.assign(v, value)
}

// addRange records the range value variable as the holder of the func
// literals in a map, slice or array literal that is ranged over in place.
func (s sourceSet) addRange(n *ast.RangeStmt) {
	ranged, isLiteral := ast.Unparen(n.X).(*ast.CompositeLit)
	value, isNamed := n.Value.(*ast.Ident)
	if !isLiteral || !isNamed {
		return
	}
	v, ok := s.pass.TypesInfo.ObjectOf(value).(*types.Var)
	if !ok {
		return
	}
	for _, elt := range ranged.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			elt = kv.Value
		}
		if lit, ok := ast.Unparen(elt).(*ast.FuncLit); ok {
			s.holders[lit] = v.Origin()
		}
	}
}

// valueAt returns the source of the i'th of n values taken from values:
// either one expression each, or one call that gives all of them.
func valueAt(i, n int, values []ast.Expr) source {
	if len(values) == n {
		return source{expr: values[i]}
	}
	if len(values) == 1 {
		if call, ok := ast.Unparen(values[0]).(*ast.CallExpr); ok {
			return source{expr: call, result: i}
		}
	}
	return source{}
}

// addAssign records the sources of an assignment's left-hand sides.
func (s sourceSet) addAssign(n *ast.AssignStmt) {
	for i, lhs := range n.Lhs {
		value := valueAt(i, len(n.Lhs), n.Rhs)
		switch l := ast.Unparen(lhs).(type) {
		case *ast.Ident:
			s.addVar(l, value)
		case *ast.SelectorExpr:
			s.addField(s.pass.TypesInfo.ObjectOf(l.Sel), value)
		}
	}
}

// addLiteral records the field values of a struct literal.
func (s sourceSet) addLiteral(n *ast.CompositeLit) {
	t := s.pass.TypesInfo.TypeOf(n)
	if t == nil {
		return
	}
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return
	}
	for i, elt := range n.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if name, ok := kv.Key.(*ast.Ident); ok {
				s.addField(s.pass.TypesInfo.ObjectOf(name), source{expr: kv.Value})
			}
		} else if i < st.NumFields() {
			s.addField(st.Field(i), source{expr: elt})
		}
	}
}

// addCall records a call's arguments as sources of the parameters of a
// test-file function it calls.
func (s sourceSet) addCall(n *ast.CallExpr) {
	fn := calledFunc(s.pass, n.Fun)
	if fn == nil || !s.testFunc[fn.Origin()] {
		return
	}
	args := s.followableArgs(n)
	if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
		if selection := s.pass.TypesInfo.Selections[sel]; selection != nil && selection.Kind() == types.MethodExpr {
			args = nil
		}
	}
	s.addArgs(fn.Signature(), args)
}

// followableArgs returns the arguments of a call, or none when one call
// supplies them all.
func (s sourceSet) followableArgs(n *ast.CallExpr) []ast.Expr {
	if len(n.Args) == 1 {
		if _, ok := s.pass.TypesInfo.TypeOf(n.Args[0]).(*types.Tuple); ok {
			return nil
		}
	}
	return n.Args
}

// addArgs records args as the sources of sig's parameters. The variadic
// parameter, and one with no argument, has a source that cannot be
// followed.
func (s sourceSet) addArgs(sig *types.Signature, args []ast.Expr) {
	params := sig.Params()
	for i := range params.Len() {
		var value source
		variadic := sig.Variadic() && i == params.Len()-1
		if i < len(args) && !variadic {
			value.expr = args[i]
		}
		s.add(params.At(i), 0, value)
	}
}

// addFunc records the returned expressions of a function as sources of
// its results, not looking into function literals.
func (s sourceSet) addFunc(fn *types.Func, decl *ast.FuncDecl) {
	results := fn.Signature().Results().Len()
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			for i := range results {
				s.add(fn, i, valueAt(i, results, n.Results))
			}
		}
		return true
	})
}

// addFuncLits records the sources of the parameters of every func literal
// in files. A literal's calls are all seen when the variable or field
// that holds it is only ever called; otherwise its parameters cannot be
// followed.
func (s sourceSet) addFuncLits(files []*ast.File) {
	calls, escaped := holderUses(s.pass, files)
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.FuncLit)
			if !ok {
				return true
			}
			sig, ok := s.pass.TypesInfo.TypeOf(lit).(*types.Signature)
			if !ok {
				return true
			}
			holder, held := s.holders[lit]
			if !held || escaped[holder] {
				s.addArgs(sig, nil)
				return true
			}
			for _, call := range calls[holder] {
				s.addArgs(sig, s.followableArgs(call))
			}
			return true
		})
	}
}

// holderUses returns, per variable or field, the calls of its value, and
// whether it is used in a way that lets the value be called elsewhere:
// anything but a call, an assignment to it, a composite-literal key or a
// comparison with nil. A named result counts, as a bare return passes it
// on.
func holderUses(pass *analysis.Pass, files []*ast.File) (map[types.Object][]*ast.CallExpr, map[types.Object]bool) {
	calls := map[types.Object][]*ast.CallExpr{}
	escaped := map[types.Object]bool{}
	harmless := map[*ast.Ident]bool{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				id := lastIdent(n.Fun)
				harmless[id] = true
				if v, ok := pass.TypesInfo.Uses[id].(*types.Var); ok {
					calls[v.Origin()] = append(calls[v.Origin()], n)
				}
			case *ast.AssignStmt:
				for _, lhs := range n.Lhs {
					harmless[lastIdent(lhs)] = true
				}
			case *ast.KeyValueExpr:
				harmless[lastIdent(n.Key)] = true
			case *ast.BinaryExpr:
				if n.Op == token.EQL || n.Op == token.NEQ {
					if pass.TypesInfo.Types[n.Y].IsNil() {
						harmless[lastIdent(n.X)] = true
					}
					if pass.TypesInfo.Types[n.X].IsNil() {
						harmless[lastIdent(n.Y)] = true
					}
				}
			case *ast.FuncType:
				if n.Results != nil {
					for _, field := range n.Results.List {
						for _, name := range field.Names {
							escaped[pass.TypesInfo.Defs[name]] = true
						}
					}
				}
			case *ast.Ident:
				if v, ok := pass.TypesInfo.Uses[n].(*types.Var); ok && !harmless[n] {
					escaped[v.Origin()] = true
				}
			}
			return true
		})
	}
	return calls, escaped
}

// collectSources gathers the sources of every variable, field, parameter
// and function result in files. Parameters of a function declared in a
// test file take the call sites' arguments; a function used as a value,
// or a method that an interface the package uses declares and its
// receiver implements, has an unfollowable source.
func collectSources(pass *analysis.Pass, files []*ast.File) map[key][]source {
	s := sourceSet{
		pass:     pass,
		sources:  map[key][]source{},
		testFunc: map[*types.Func]bool{},
		holders:  map[*ast.FuncLit]types.Object{},
	}
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, file := range files {
		for _, d := range file.Decls {
			if decl, ok := d.(*ast.FuncDecl); ok {
				if fn, ok := pass.TypesInfo.Defs[decl.Name].(*types.Func); ok {
					s.testFunc[fn] = true
					decls[fn] = decl
				}
			}
		}
	}
	for fn, decl := range decls {
		if decl.Body != nil {
			s.addFunc(fn, decl)
		}
	}
	ifaces := interfacesInPlay(pass)
	for fn := range decls {
		if implementsInterfaceMethod(fn, ifaces) {
			s.addArgs(fn.Signature(), nil)
		}
	}
	callees := map[*ast.Ident]bool{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				s.addAssign(n)
			case *ast.RangeStmt:
				s.addRange(n)
			case *ast.ValueSpec:
				for i, id := range n.Names {
					s.addVar(id, valueAt(i, len(n.Names), n.Values))
				}
			case *ast.CompositeLit:
				s.addLiteral(n)
			case *ast.CallExpr:
				s.addCall(n)
				callees[lastIdent(n.Fun)] = true
			case *ast.Ident:
				// A function used as a value can be called with
				// anything, so its parameters are unfollowable.
				if fn, ok := pass.TypesInfo.Uses[n].(*types.Func); ok && s.testFunc[fn.Origin()] && !callees[n] {
					s.addArgs(fn.Signature(), nil)
				}
			}
			return true
		})
	}
	s.addFuncLits(files)
	return s.sources
}

// interfacesInPlay returns the interface types with at least one method
// that the package mentions or declares, or that a called function
// takes as a parameter, each once.
func interfacesInPlay(pass *analysis.Pass) []*types.Interface {
	var found []*types.Interface
	add := func(t types.Type) {
		if t == nil {
			return
		}
		iface, ok := t.Underlying().(*types.Interface)
		if !ok || iface.NumMethods() == 0 {
			return
		}
		for _, f := range found {
			if types.Identical(f, iface) {
				return
			}
		}
		found = append(found, iface)
	}
	for _, tv := range pass.TypesInfo.Types {
		add(tv.Type)
		// A callee's parameter types: a value passed to a function
		// that takes an interface is converted to it.
		if sig, ok := tv.Type.(*types.Signature); ok {
			params := sig.Params()
			for i := range params.Len() {
				pt := params.At(i).Type()
				if sl, ok := pt.(*types.Slice); ok && sig.Variadic() && i == params.Len()-1 {
					pt = sl.Elem()
				}
				add(pt)
			}
		}
	}
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		if tn, ok := scope.Lookup(name).(*types.TypeName); ok {
			add(tn.Type())
		}
	}
	return found
}

// implementsInterfaceMethod reports whether fn is a method named by
// one of ifaces whose receiver type, or a pointer to it, implements
// that interface.
func implementsInterfaceMethod(fn *types.Func, ifaces []*types.Interface) bool {
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	t := recv.Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	for _, iface := range ifaces {
		if !types.Implements(t, iface) && !types.Implements(types.NewPointer(t), iface) {
			continue
		}
		for i := range iface.NumMethods() {
			if iface.Method(i).Name() == fn.Name() {
				return true
			}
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

// isPathFunc reports whether fn is the function name of path/filepath or
// path.
func isPathFunc(fn *types.Func, name string) bool {
	if fn.Name() != name || fn.Pkg() == nil {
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
	if fn.Signature().Recv() != nil {
		return "", false
	}
	return fn.Name(), true
}

func calledFunc(pass *analysis.Pass, fun ast.Expr) *types.Func {
	fn, _ := pass.TypesInfo.Uses[lastIdent(fun)].(*types.Func)
	return fn
}

// lastIdent returns the identifier that names expr: expr itself or a
// selector's field or method, else nil.
func lastIdent(expr ast.Expr) *ast.Ident {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	}
	return nil
}

// origin returns the generic declaration of an instantiated variable,
// field or function.
func origin(obj types.Object) types.Object {
	switch o := obj.(type) {
	case *types.Var:
		return o.Origin()
	case *types.Func:
		return o.Origin()
	}
	return obj
}

func inTestFile(pass *analysis.Pass, pos token.Pos) bool {
	file := pass.Fset.File(pos)
	return file != nil && strings.HasSuffix(file.Name(), "_test.go")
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
