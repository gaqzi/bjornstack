// Package analyzer holds the guards that the v-test-a-builders
// convention unlocks (guards/go/catalog.md, "Conventions that
// unlock guards", "Conventions already in go.md"): shared builders live
// in package testsetup/a (languages/go.md builders-a), and every builder has
// an EdgeCases() method (strategies/test-data-builders.md step 6
// declare-edge-cases, "'Edge cases' is the one name").
//
// Builders finds the builders of a testsetup/a package and exports them as
// a package fact, so test packages that import testsetup/a know which types
// have a builder and which With* methods it has.
package analyzer

import (
	"go/ast"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Builder describes one builder in a testsetup/a package.
type Builder struct {
	// Name is the builder type's name, such as OrderBuilder.
	Name string
	// Builds is the built type, as "import/path.Name".
	Builds string
	// Methods lists the builder's method names, sorted.
	Methods []string
}

// BuilderSet is the package fact Builders exports on a testsetup/a package.
type BuilderSet struct {
	Builders []Builder
}

// AFact marks BuilderSet as a fact.
func (*BuilderSet) AFact() {}

func (s *BuilderSet) String() string {
	var names []string
	for _, b := range s.Builders {
		names = append(names, b.Name+"->"+b.Builds)
	}
	return "builders(" + strings.Join(names, ",") + ")"
}

// BuildersResult indexes every builder the package can see, its own and
// its dependencies', by built type and by builder type. A pass imports
// only its own analyzer's facts, so Builders copies them here for the
// analyzers that require it.
type BuildersResult struct {
	ByBuilt   map[string]Builder
	ByBuilder map[string]Builder
}

// Builders exports a testsetup/a package's builders as a fact.
var Builders = &analysis.Analyzer{
	Name:       "testabuilders",
	Doc:        "finds testsetup/a builders and exports them as a package fact (v-test-a-builders)",
	Run:        runBuilders,
	FactTypes:  []analysis.Fact{new(BuilderSet)},
	ResultType: reflect.TypeFor[*BuildersResult](),
}

// All is every analyzer in this package, Builders first.
var All = []*analysis.Analyzer{Builders, EdgeCases, WholeValue, ModifyFields}

func runBuilders(pass *analysis.Pass) (any, error) {
	result := &BuildersResult{ByBuilt: map[string]Builder{}, ByBuilder: map[string]Builder{}}
	add := func(pkgPath string, b Builder) {
		result.ByBuilt[b.Builds] = b
		result.ByBuilder[pkgPath+"."+b.Name] = b
	}
	for _, f := range pass.AllPackageFacts() {
		if set, ok := f.Fact.(*BuilderSet); ok {
			for _, b := range set.Builders {
				add(f.Package.Path(), b)
			}
		}
	}
	if !isTestA(pass.Pkg.Path()) {
		return result, nil
	}
	set := &BuilderSet{}
	for _, b := range findBuilders(pass.Pkg) {
		set.Builders = append(set.Builders, b)
		add(pass.Pkg.Path(), b)
	}
	if len(set.Builders) > 0 {
		pass.ExportPackageFact(set)
	}
	return result, nil
}

// findBuilders returns the named types of pkg with a Build method that
// takes nothing and returns one named type (pointers followed).
func findBuilders(pkg *types.Package) []Builder {
	var out []Builder
	for _, name := range pkg.Scope().Names() {
		tn, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		mset := types.NewMethodSet(types.NewPointer(tn.Type()))
		build := mset.Lookup(pkg, "Build")
		if build == nil {
			continue
		}
		sig := build.Obj().Type().(*types.Signature)
		if sig.Params().Len() != 0 || sig.Results().Len() != 1 {
			continue
		}
		built := namedKey(sig.Results().At(0).Type())
		if built == "" {
			continue
		}
		b := Builder{Name: tn.Name(), Builds: built}
		for sel := range mset.Methods() {
			b.Methods = append(b.Methods, sel.Obj().Name())
		}
		slices.Sort(b.Methods)
		out = append(out, b)
	}
	return out
}

// namedKey returns "import/path.Name" for a named type, pointers
// followed, or "" for any other type.
func namedKey(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return ""
	}
	return named.Obj().Pkg().Path() + "." + named.Obj().Name()
}

func isTestA(path string) bool {
	return path == "testsetup/a" || strings.HasSuffix(path, "/testsetup/a")
}

func isTestFile(pass *analysis.Pass, file *ast.File) bool {
	return strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go")
}

// EdgeCases checks the edge-case half of catalog row c-builders-states
// (languages/go.md builders-states; strategies/test-data-builders.md
// declare-edge-cases): every testsetup/a builder has an EdgeCases() method.
var EdgeCases = &analysis.Analyzer{
	Name:     "edgecases",
	Doc:      "reports a testsetup/a builder with no EdgeCases() method (c-builders-states)",
	Run:      runEdgeCases,
	Requires: []*analysis.Analyzer{Builders},
}

func runEdgeCases(pass *analysis.Pass) (any, error) {
	if !isTestA(pass.Pkg.Path()) {
		return nil, nil
	}
	for _, b := range findBuilders(pass.Pkg) {
		if slices.Contains(b.Methods, "EdgeCases") {
			continue
		}
		obj := pass.Pkg.Scope().Lookup(b.Name)
		pass.Reportf(obj.Pos(), "builder %s has no EdgeCases() method: declare what is not the happy path (edgecases)", b.Name)
	}
	return nil, nil
}
