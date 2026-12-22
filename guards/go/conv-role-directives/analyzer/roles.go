// Package analyzer holds the guards that the v-role-directives
// convention unlocks (guards/go/catalog.md, "Conventions that
// unlock guards"): a package says it is an edge or a domain with
// //bs:edge or //bs:domain in its package doc comment, and a type says
// it is a coordinator with //bs:coordinator on its declaration.
// directivePlaces lists these and every other bjornstack directive.
//
// Roles reads the directives and exports them as facts, so a package's
// role is known to the packages that import it. The other analyzers
// require Roles and check one catalog row each.
package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// PackageRole is the package fact Roles exports for a package whose doc
// comment holds //bs:edge or //bs:domain. CallsNetwork is set when a
// non-test file of the package imports the client of a network service
// (CallsNetworkService).
type PackageRole struct {
	Edge         bool
	Domain       bool
	CallsNetwork bool
}

// AFact marks PackageRole as a fact.
func (*PackageRole) AFact() {}

func (r *PackageRole) String() string {
	var roles []string
	if r.Edge {
		roles = append(roles, "edge")
	}
	if r.Domain {
		roles = append(roles, "domain")
	}
	return "role(" + strings.Join(roles, ",") + ")"
}

// Coordinator is the object fact Roles exports on a type declared with
// //bs:coordinator. HandlesFailure is set by
// //bs:coordinator handles-failure.
type Coordinator struct {
	HandlesFailure bool
}

// AFact marks Coordinator as a fact.
func (*Coordinator) AFact() {}

func (c *Coordinator) String() string {
	if c.HandlesFailure {
		return "coordinator(handles-failure)"
	}
	return "coordinator"
}

// packageModule is the package fact Roles exports for every package the
// driver gives a module path, so an importer can tell its own module's
// packages from those of a module nested below its path.
type packageModule struct{ Path string }

// AFact marks packageModule as a fact.
func (*packageModule) AFact() {}

func (m *packageModule) String() string { return "module(" + m.Path + ")" }

// RolesResult is what Roles hands the analyzers that require it: the
// role of the package under analysis and of every dependency, and the
// coordinator types of both, and the module path of every dependency
// whose packageModule fact the driver passes on. A pass imports only
// its own analyzer's facts, so Roles copies the facts it imported into
// its result.
type RolesResult struct {
	Package      PackageRole
	Imported     map[*types.Package]PackageRole
	Coordinators map[*types.TypeName]Coordinator
	modules      map[*types.Package]string
}

// Roles reads //bs: directives, exports the edge, domain and
// coordinator ones as facts and reports a directive whose name is not
// in directivePlaces, or one that is not in the doc comment its place
// there names (a blank line between the directive and the declaration
// detaches it). It also exports each package's module path as a fact.
var Roles = &analysis.Analyzer{
	Name:       "roles",
	Doc:        "reads //bs: directives, reports an unknown or misplaced one and exports //bs:edge, //bs:domain and //bs:coordinator as facts (v-role-directives)",
	Run:        runRoles,
	FactTypes:  []analysis.Fact{new(PackageRole), new(Coordinator), new(packageModule)},
	ResultType: reflect.TypeFor[*RolesResult](),
}

const directivePrefix = "//bs:"

// place is the kind of doc comment a directive goes in, worded as the
// report names it.
type place string

const (
	onPackage place = "a package"
	onType    place = "a type"
	onConst   place = "a const"
	onFunc    place = "a function or method"
)

// directivePlaces is every bjornstack directive and the place it goes.
// A convention that adds a directive adds it here.
var directivePlaces = map[string]place{
	"edge":                onPackage,
	"domain":              onPackage,
	"projector":           onPackage,
	"coordinator":         onType,
	"implemented-outside": onType,
	"flag":                onConst,
	"recover":             onFunc,
}

func runRoles(pass *analysis.Pass) (any, error) {
	result := &RolesResult{
		Imported:     map[*types.Package]PackageRole{},
		Coordinators: map[*types.TypeName]Coordinator{},
		modules:      map[*types.Package]string{},
	}
	for _, f := range pass.AllPackageFacts() {
		if f.Package == pass.Pkg {
			continue
		}
		switch fact := f.Fact.(type) {
		case *PackageRole:
			result.Imported[f.Package] = *fact
		case *packageModule:
			result.modules[f.Package] = fact.Path
		}
	}
	if pass.Module != nil && pass.Module.Path != "" {
		pass.ExportPackageFact(&packageModule{Path: pass.Module.Path})
	}
	for _, f := range pass.AllObjectFacts() {
		if c, ok := f.Fact.(*Coordinator); ok {
			if tn, ok := f.Object.(*types.TypeName); ok {
				result.Coordinators[tn] = *c
			}
		}
	}
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
		for _, c := range directives(file.Doc) {
			switch name, _ := directive(c); name {
			case "edge":
				result.Package.Edge = true
			case "domain":
				result.Package.Domain = true
			}
		}
		if importsNetworkService(file) {
			result.Package.CallsNetwork = true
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
				for _, c := range specDirectives(gen, ts.Doc) {
					name, args := directive(c)
					if name != "coordinator" {
						continue
					}
					if args != "" && args != "handles-failure" {
						pass.Reportf(c.Pos(), "unknown type directive %s: want //bs:coordinator or //bs:coordinator handles-failure (roles)", c.Text)
						continue
					}
					obj, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
					if !ok {
						continue
					}
					coord := Coordinator{HandlesFailure: args == "handles-failure"}
					result.Coordinators[obj] = coord
					pass.ExportObjectFact(obj, &coord)
				}
			}
		}
		reportUnplaced(pass, file)
	}
	if result.Package.Edge || result.Package.Domain {
		role := result.Package
		pass.ExportPackageFact(&role)
	}
	return result, nil
}

// reportUnplaced reports each //bs: line of file whose name is not in
// directivePlaces or that is not in the place named there.
func reportUnplaced(pass *analysis.Pass, file *ast.File) {
	found := docPlaces(file)
	for _, group := range file.Comments {
		for _, c := range directives(group) {
			name, _ := directive(c)
			want, known := directivePlaces[name]
			switch {
			case !known:
				pass.Reportf(c.Pos(), "unknown directive %s%s (roles)", directivePrefix, name)
			case found[c] != want:
				pass.Reportf(c.Pos(), "%s%s goes on %s: put it in that doc comment, with no blank line before the declaration (roles)", directivePrefix, name, want)
			}
		}
	}
}

// docPlaces returns the place of each //bs: line of file that is in a
// doc comment of the package or of a top-level type, const or function.
func docPlaces(file *ast.File) map[*ast.Comment]place {
	places := map[*ast.Comment]place{}
	add := func(p place, comments []*ast.Comment) {
		for _, c := range comments {
			places[c] = p
		}
	}
	add(onPackage, directives(file.Doc))
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			add(onFunc, directives(d.Doc))
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					add(onType, specDirectives(d, s.Doc))
				case *ast.ValueSpec:
					if d.Tok == token.CONST {
						add(onConst, specDirectives(d, s.Doc))
					}
				}
			}
		}
	}
	return places
}

// specDirectives returns the //bs: lines that document one spec of
// gen: those of the spec's own doc comment, and those of the block's
// doc comment when the spec is its only one.
func specDirectives(gen *ast.GenDecl, doc *ast.CommentGroup) []*ast.Comment {
	out := directives(doc)
	if len(gen.Specs) == 1 {
		out = append(out, directives(gen.Doc)...)
	}
	return out
}

// directives returns the //bs: lines of a doc comment. The parser keeps
// them in the comment group's List; CommentGroup.Text drops them.
func directives(group *ast.CommentGroup) []*ast.Comment {
	if group == nil {
		return nil
	}
	var out []*ast.Comment
	for _, c := range group.List {
		if strings.HasPrefix(c.Text, directivePrefix) {
			out = append(out, c)
		}
	}
	return out
}

func directive(c *ast.Comment) (name, args string) {
	name, args, _ = strings.Cut(strings.TrimPrefix(c.Text, directivePrefix), " ")
	return name, strings.TrimSpace(args)
}

// packageRole returns the role of pkg, the current package or a
// dependency.
func packageRole(pass *analysis.Pass, pkg *types.Package) PackageRole {
	result := pass.ResultOf[Roles].(*RolesResult)
	if pkg == pass.Pkg {
		return result.Package
	}
	return result.Imported[pkg]
}

// coordinatorOf returns the coordinator fact of the named type t, or
// false when t is not a coordinator. Pointers are followed.
func coordinatorOf(pass *analysis.Pass, t types.Type) (Coordinator, bool) {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return Coordinator{}, false
	}
	c, ok := pass.ResultOf[Roles].(*RolesResult).Coordinators[named.Obj()]
	return c, ok
}

func isTestFile(pass *analysis.Pass, file *ast.File) bool {
	return strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go")
}

// All is every analyzer in this package, Roles first.
var All = []*analysis.Analyzer{Roles, EdgeVerb, CoordLogic, CoordGlobals, CoordDoubles, TestHTTP, SiblingDomains}
