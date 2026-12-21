// Package analyzer reports test code that writes files outside
// t.TempDir() and t.ArtifactDir().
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

// scopedVars returns the objects in files whose every source is a
// scoped path, found by iterating until no object changes, so an
// object fed only by itself stays unscoped. An object with no source
// is never scoped. The objects are variables, struct fields declared
// in a test file, parameters of functions declared in a test file
// (sources are the call sites' arguments; a function used as a value, or
// a method that an interface the package uses declares and its receiver
// implements, has an unfollowable source), and such functions
// themselves with one result (sources are the returned expressions).
func scopedVars(pass *analysis.Pass, files []*ast.File) map[types.Object]bool {
	assigned := collectSources(pass, files)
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

// sourceSet records, per object, the expressions that supply its value;
// a nil expression is a source the analyzer cannot follow.
type sourceSet struct {
	pass     *analysis.Pass
	sources  map[types.Object][]ast.Expr
	testFunc map[*types.Func]bool
}

func (s sourceSet) add(obj types.Object, value ast.Expr) {
	s.sources[obj] = append(s.sources[obj], value)
}

// addVar records a source for a variable that is not a field.
func (s sourceSet) addVar(id *ast.Ident, value ast.Expr) {
	if v, ok := s.pass.TypesInfo.ObjectOf(id).(*types.Var); ok && !v.IsField() {
		s.add(v, value)
	}
}

// addField records a source for a struct field declared in a test file.
func (s sourceSet) addField(obj types.Object, value ast.Expr) {
	v, ok := obj.(*types.Var)
	if !ok || !v.IsField() || !strings.HasSuffix(s.pass.Fset.File(v.Pos()).Name(), "_test.go") {
		return
	}
	s.add(v, value)
}

// addAssign records the sources of an assignment's left-hand sides.
func (s sourceSet) addAssign(n *ast.AssignStmt) {
	for i, lhs := range n.Lhs {
		var value ast.Expr
		if len(n.Lhs) == len(n.Rhs) {
			value = n.Rhs[i]
		}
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
			if key, ok := kv.Key.(*ast.Ident); ok {
				s.addField(s.pass.TypesInfo.ObjectOf(key), kv.Value)
			}
		} else if i < st.NumFields() {
			s.addField(st.Field(i), elt)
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
	sig := fn.Type().(*types.Signature)
	params := sig.Params()
	unfollowable := n.Ellipsis.IsValid()
	if _, ok := s.pass.TypesInfo.TypeOf(n.Fun).(*types.Signature); ok && len(n.Args) == 1 {
		_, unfollowable = s.pass.TypesInfo.TypeOf(n.Args[0]).(*types.Tuple)
	}
	if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
		if selection := s.pass.TypesInfo.Selections[sel]; selection != nil && selection.Kind() == types.MethodExpr {
			unfollowable = true
		}
	}
	for i := range params.Len() {
		var value ast.Expr
		if !unfollowable && !(sig.Variadic() && i == params.Len()-1) && i < len(n.Args) {
			value = n.Args[i]
		}
		s.add(params.At(i), value)
	}
}

// addFunc records the returned expressions of a one-result function as
// sources of the function, not looking into function literals.
func (s sourceSet) addFunc(fn *types.Func, decl *ast.FuncDecl) {
	if fn.Type().(*types.Signature).Results().Len() != 1 {
		return
	}
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			var value ast.Expr
			if len(n.Results) == 1 {
				value = n.Results[0]
			}
			s.add(fn, value)
		}
		return true
	})
}

// collectSources gathers the sources of every variable, field,
// parameter and function result in files.
func collectSources(pass *analysis.Pass, files []*ast.File) map[types.Object][]ast.Expr {
	s := sourceSet{pass: pass, sources: map[types.Object][]ast.Expr{}, testFunc: map[*types.Func]bool{}}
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
			params := fn.Type().(*types.Signature).Params()
			for i := range params.Len() {
				s.add(params.At(i), nil)
			}
		}
	}
	callees := map[*ast.Ident]bool{}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				s.addAssign(n)
			case *ast.ValueSpec:
				for i, id := range n.Names {
					var value ast.Expr
					if i < len(n.Values) {
						value = n.Values[i]
					}
					s.addVar(id, value)
				}
			case *ast.CompositeLit:
				s.addLiteral(n)
			case *ast.CallExpr:
				s.addCall(n)
				switch f := ast.Unparen(n.Fun).(type) {
				case *ast.Ident:
					callees[f] = true
				case *ast.SelectorExpr:
					callees[f.Sel] = true
				}
			case *ast.Ident:
				// A function used as a value can be called with
				// anything, so its parameters are unfollowable.
				if fn, ok := pass.TypesInfo.Uses[n].(*types.Func); ok && s.testFunc[fn.Origin()] && !callees[n] {
					params := fn.Type().(*types.Signature).Params()
					for i := range params.Len() {
						s.add(params.At(i), nil)
					}
				}
			}
			return true
		})
	}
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
	recv := fn.Type().(*types.Signature).Recv()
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

// isScoped reports whether expr is t.TempDir(), t.ArtifactDir(), a
// variable or struct field holding one, a call of a test-file function
// whose every return is one, filepath.Join or path.Join whose first
// argument is one, or a string concatenation that starts with one.
func isScoped(pass *analysis.Pass, scoped map[types.Object]bool, expr ast.Expr) bool {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return scoped[pass.TypesInfo.ObjectOf(e)]
	case *ast.SelectorExpr:
		return scoped[pass.TypesInfo.ObjectOf(e.Sel)]
	case *ast.BinaryExpr:
		return e.Op == token.ADD && isScoped(pass, scoped, e.X)
	case *ast.CallExpr:
		if isTestingDir(pass, e.Fun) {
			return true
		}
		if isJoin(pass, e.Fun) && len(e.Args) > 0 {
			return isScoped(pass, scoped, e.Args[0])
		}
		if fn := calledFunc(pass, e.Fun); fn != nil {
			return scoped[fn.Origin()]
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
