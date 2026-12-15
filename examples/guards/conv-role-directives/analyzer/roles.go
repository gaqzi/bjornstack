// Package analyzer holds the guards that the v-role-directives
// convention unlocks (docs/guards/go-catalog.md, "Conventions that
// unlock guards"): a package says it is an edge or a domain with
// //bs:edge or //bs:domain in its package doc comment, and a type says
// it is a coordinator with //bs:coordinator on its declaration.
//
// Roles reads the directives and exports them as facts, so a package's
// role is known to the packages that import it. The other analyzers
// require Roles and check one catalog row each.
package analyzer

import (
	"go/ast"
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// PackageRole is the package fact Roles exports for a package whose doc
// comment holds //bs:edge or //bs:domain.
type PackageRole struct {
	Edge   bool
	Domain bool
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

// RolesResult is what Roles hands the analyzers that require it: the
// role of the package under analysis and of every dependency, and the
// coordinator types of both. A pass imports only its own analyzer's
// facts, so Roles copies the facts it imported into its result.
type RolesResult struct {
	Package      PackageRole
	Imported     map[*types.Package]PackageRole
	Coordinators map[*types.TypeName]Coordinator
}

// Roles reads //bs: directives, exports them as facts and reports a
// directive it cannot place: an unknown name, or one that is not in a
// package or type doc comment (a blank line between the directive and
// the declaration detaches it).
var Roles = &analysis.Analyzer{
	Name:       "roles",
	Doc:        "reads //bs:edge, //bs:domain and //bs:coordinator directives and exports them as facts (v-role-directives)",
	Run:        runRoles,
	FactTypes:  []analysis.Fact{new(PackageRole), new(Coordinator)},
	ResultType: reflect.TypeFor[*RolesResult](),
}

const directivePrefix = "//bs:"

func runRoles(pass *analysis.Pass) (any, error) {
	result := &RolesResult{
		Imported:     map[*types.Package]PackageRole{},
		Coordinators: map[*types.TypeName]Coordinator{},
	}
	for _, f := range pass.AllPackageFacts() {
		if role, ok := f.Fact.(*PackageRole); ok && f.Package != pass.Pkg {
			result.Imported[f.Package] = *role
		}
	}
	for _, f := range pass.AllObjectFacts() {
		if c, ok := f.Fact.(*Coordinator); ok {
			if tn, ok := f.Object.(*types.TypeName); ok {
				result.Coordinators[tn] = *c
			}
		}
	}
	placed := map[*ast.Comment]bool{}
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
		for _, c := range directives(file.Doc) {
			placed[c] = true
			switch name, _ := directive(c); name {
			case "edge":
				result.Package.Edge = true
			case "domain":
				result.Package.Domain = true
			default:
				pass.Reportf(c.Pos(), "unknown package directive %s: want //bs:edge or //bs:domain (roles)", c.Text)
			}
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
				docs := directives(ts.Doc)
				if len(gen.Specs) == 1 {
					docs = append(docs, directives(gen.Doc)...)
				}
				for _, c := range docs {
					placed[c] = true
					name, args := directive(c)
					if name != "coordinator" || (args != "" && args != "handles-failure") {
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
		for _, group := range file.Comments {
			for _, c := range group.List {
				if strings.HasPrefix(c.Text, directivePrefix) && !placed[c] {
					pass.Reportf(c.Pos(), "directive %s is not in a package or type doc comment; a blank line before the declaration detaches it (roles)", c.Text)
				}
			}
		}
	}
	if result.Package.Edge || result.Package.Domain {
		role := result.Package
		pass.ExportPackageFact(&role)
	}
	return result, nil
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
