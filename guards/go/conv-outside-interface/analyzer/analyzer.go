// Package analyzer holds the guards that the v-outside-interface
// convention unlocks (guards/go/catalog.md, "Conventions that
// unlock guards", "v-outside-interface"): an exported interface that is
// one of iface-consumer's exceptions (the product, a run-time choice,
// an import-cycle break) carries //bs:implemented-outside, and every
// other interface is a consumer's.
package analyzer

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Outside is the object fact IfaceConsumer exports on an interface
// marked //bs:implemented-outside, so packages that import it know.
type Outside struct{}

// AFact marks Outside as a fact.
func (*Outside) AFact() {}

func (*Outside) String() string { return "implemented-outside" }

// Marker is the directive that marks an interface.
const Marker = "//bs:implemented-outside"

// IfaceConsumer checks catalog row c-iface-consumer (languages/go.md
// iface-consumer, under "Interfaces"):
//
//   - an unmarked exported interface that a type in its own package
//     implements fails;
//   - an exported function or method returning an unmarked interface
//     declared in this module fails (error and other modules'
//     interfaces pass);
//   - an unexported interface's method that its package never calls
//     through it fails.
//
// The first two skip an interface whose methods are all unexported.
var IfaceConsumer = &analysis.Analyzer{
	Name:      "ifaceconsumer",
	Doc:       "checks interfaces against //bs:implemented-outside (c-iface-consumer)",
	Run:       run,
	FactTypes: []analysis.Fact{new(Outside)},
}

func run(pass *analysis.Pass) (any, error) {
	marked := markedInterfaces(pass)
	for obj := range marked {
		pass.ExportObjectFact(obj, &Outside{})
	}
	ifaces := declaredInterfaces(pass)
	checkImplementedHere(pass, ifaces, marked)
	checkReturns(pass, marked)
	checkUncalled(pass, ifaces, marked)
	return nil, nil
}

// markedInterfaces reads the marker from type doc comments in non-test
// files, and reports a marker it cannot place.
func markedInterfaces(pass *analysis.Pass) map[*types.TypeName]bool {
	marked := map[*types.TypeName]bool{}
	placed := map[*ast.Comment]bool{}
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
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
				docs := markers(ts.Doc)
				if len(gen.Specs) == 1 {
					docs = append(docs, markers(gen.Doc)...)
				}
				if len(docs) == 0 {
					continue
				}
				obj, _ := pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
				for _, c := range docs {
					placed[c] = true
					if obj == nil || !types.IsInterface(obj.Type()) {
						pass.Reportf(c.Pos(), "%s on %s, which is not an interface (ifaceconsumer)", Marker, ts.Name.Name)
						continue
					}
					marked[obj] = true
				}
			}
		}
		for _, group := range file.Comments {
			for _, c := range group.List {
				if strings.HasPrefix(c.Text, Marker) && !placed[c] {
					pass.Reportf(c.Pos(), "%s is not in a type doc comment; a blank line before the declaration detaches it (ifaceconsumer)", Marker)
				}
			}
		}
	}
	return marked
}

// IsMarked reports whether a doc comment group holds the marker. The
// parser keeps directive lines in CommentGroup.List; Text drops them.
func IsMarked(group *ast.CommentGroup) bool {
	return len(markers(group)) > 0
}

func markers(group *ast.CommentGroup) []*ast.Comment {
	if group == nil {
		return nil
	}
	var out []*ast.Comment
	for _, c := range group.List {
		if c.Text == Marker || strings.HasPrefix(c.Text, Marker+" ") {
			out = append(out, c)
		}
	}
	return out
}

// declaredInterfaces returns the interfaces declared at package level
// in non-test files, in source order.
func declaredInterfaces(pass *analysis.Pass) []*types.TypeName {
	var out []*types.TypeName
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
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
				if obj, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName); ok && types.IsInterface(obj.Type()) && !obj.IsAlias() {
					out = append(out, obj)
				}
			}
		}
	}
	return out
}

func checkImplementedHere(pass *analysis.Pass, ifaces []*types.TypeName, marked map[*types.TypeName]bool) {
	var concrete []*types.TypeName
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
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
				if obj, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName); ok && !types.IsInterface(obj.Type()) {
					concrete = append(concrete, obj)
				}
			}
		}
	}
	for _, iface := range ifaces {
		it := iface.Type().Underlying().(*types.Interface)
		if !iface.Exported() || marked[iface] || it.NumMethods() == 0 || !it.IsMethodSet() || sealed(it) {
			continue
		}
		for _, c := range concrete {
			if types.Implements(c.Type(), it) || types.Implements(types.NewPointer(c.Type()), it) {
				pass.Reportf(iface.Pos(), "exported interface %s is implemented by %s in its own package: return the concrete type and let consumers declare the interface, or mark it %s (ifaceconsumer)", iface.Name(), c.Name(), Marker)
				break
			}
		}
	}
}

func checkReturns(pass *analysis.Pass, marked map[*types.TypeName]bool) {
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || !fd.Name.IsExported() || fd.Type.Results == nil {
				continue
			}
			for _, field := range fd.Type.Results.List {
				named, ok := pass.TypesInfo.TypeOf(field.Type).(*types.Named)
				if !ok || !types.IsInterface(named) || named.Obj().Pkg() == nil {
					continue
				}
				obj := named.Obj()
				if marked[obj] || pass.ImportObjectFact(obj, new(Outside)) || !inModule(pass, obj.Pkg()) || sealed(named.Underlying().(*types.Interface)) {
					continue
				}
				pass.Reportf(field.Type.Pos(), "%s returns interface %s, which is not marked %s: return the concrete type (ifaceconsumer)", fd.Name.Name, types.TypeString(named, packageName(pass.Pkg)), Marker)
			}
		}
	}
}

// sealed reports whether it has methods and all of them, embedded ones
// included, are unexported, so no consumer elsewhere could declare it.
func sealed(it *types.Interface) bool {
	for m := range it.Methods() {
		if m.Exported() {
			return false
		}
	}
	return it.NumMethods() > 0
}

// inModule reports whether pkg is the package under analysis or, when
// the driver says which module this is, a package of the same module.
// Interfaces of other modules and the standard library cannot carry
// the marker, so they are left alone.
func inModule(pass *analysis.Pass, pkg *types.Package) bool {
	if pkg == pass.Pkg {
		return true
	}
	if pass.Module == nil || pass.Module.Path == "" {
		return false
	}
	return pkg.Path() == pass.Module.Path || strings.HasPrefix(pkg.Path(), pass.Module.Path+"/")
}

func checkUncalled(pass *analysis.Pass, ifaces []*types.TypeName, marked map[*types.TypeName]bool) {
	called := map[*types.Func]bool{}
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if s, ok := pass.TypesInfo.Selections[sel]; ok && s.Kind() == types.MethodVal {
				if fn, ok := s.Obj().(*types.Func); ok {
					called[fn] = true
				}
			}
			return true
		})
	}
	for _, iface := range ifaces {
		if iface.Exported() || marked[iface] {
			continue
		}
		it := iface.Type().Underlying().(*types.Interface)
		for m := range it.ExplicitMethods() {
			if !called[m] {
				pass.Reportf(m.Pos(), "method %s of consumer interface %s is never called through it in this package: drop it from the interface (ifaceconsumer)", m.Name(), iface.Name())
			}
		}
	}
}

func isTestFile(pass *analysis.Pass, file *ast.File) bool {
	return strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go")
}

// packageName qualifies a type by package name, and not at all inside
// pkg itself.
func packageName(pkg *types.Package) types.Qualifier {
	return func(other *types.Package) string {
		if other == pkg {
			return ""
		}
		return other.Name()
	}
}
