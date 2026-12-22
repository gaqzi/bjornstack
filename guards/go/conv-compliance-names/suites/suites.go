// Package suites finds interfaces that need a compliance suite and
// implementations whose tests do not run it.
//
// Rule: languages/go.md compliance-suite (heading "Compliance
// suites"): when an interface has two implementations, or one plus a
// stateful test double, one exported <Interface>Test in the test-only
// package <pkg>test runs against each, and "each implementation wires
// its factory in a thin test". With that name fixed, and doubles kept
// under testsetup/a (go.md doubles-home), both halves are binary checks.
// Catalog row c-compliance-suite, convention v-compliance-names.
package suites

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Finding is one missing suite or one implementation that skips it.
type Finding struct {
	Pos     token.Position
	Message string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s: %s", f.Pos, f.Message)
}

// Load loads the packages that patterns match, relative to dir, with
// their tests, syntax and types.
func Load(dir string, patterns ...string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Dir:   dir,
		Tests: true,
		Mode:  packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
	}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, fmt.Errorf("load %v: %v", patterns, err)
	}
	var errs []string
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			errs = append(errs, e.Error())
		}
	})
	if len(errs) > 0 {
		return nil, fmt.Errorf("load %v: %s", patterns, strings.Join(errs, "; "))
	}
	return pkgs, nil
}

type impl struct {
	obj    *types.TypeName
	pkg    *packages.Package
	double bool
}

// Missing returns, sorted by position, each exported interface with
// two implementations, or one and a testsetup/a double, that has no
// <pkg>test.<Iface>Test, and each implementation (double included)
// whose package's tests never call the suite that exists. An interface
// whose methods are all unexported is skipped.
func Missing(pkgs []*packages.Package) []Finding {
	var plain []*packages.Package
	called := map[string]map[string]bool{} // tested package path -> suite keys
	for _, p := range pkgs {
		switch {
		case p.ID == p.PkgPath && !strings.HasSuffix(p.PkgPath, ".test"):
			plain = append(plain, p)
		case strings.Contains(p.ID, " ["):
			tested := strings.TrimSuffix(p.PkgPath, "_test")
			if called[tested] == nil {
				called[tested] = map[string]bool{}
			}
			for k := range suiteCalls(p) {
				called[tested][k] = true
			}
		}
	}

	sort.Slice(plain, func(i, j int) bool { return plain[i].PkgPath < plain[j].PkgPath })
	names := map[string]bool{}
	for _, p := range plain {
		names[p.Types.Name()] = true
	}
	isSuitePackage := func(p *packages.Package) bool {
		base, ok := strings.CutSuffix(p.Types.Name(), "test")
		return ok && names[base]
	}

	var found []Finding
	for _, p := range plain {
		if isSuitePackage(p) || isDoublePackage(p) {
			continue
		}
		for _, name := range p.Types.Scope().Names() {
			obj, ok := p.Types.Scope().Lookup(name).(*types.TypeName)
			if !ok || !obj.Exported() || !types.IsInterface(obj.Type()) {
				continue
			}
			iface := obj.Type().Underlying().(*types.Interface)
			if iface.NumMethods() == 0 || sealed(iface) {
				continue
			}
			impls := implementations(plain, iface, isSuitePackage)
			if !needsSuite(impls) {
				continue
			}
			suitePkg := p.Types.Name() + "test"
			suite := obj.Name() + "Test"
			suiteKey, ok := findSuite(plain, suitePkg, suite)
			if !ok {
				found = append(found, Finding{
					Pos: p.Fset.Position(obj.Pos()),
					Message: fmt.Sprintf("%s.%s has %s but no %s.%s (compliance-suite)",
						p.Types.Name(), obj.Name(), describe(impls), suitePkg, suite),
				})
				continue
			}
			for _, im := range impls {
				if called[im.pkg.PkgPath][suiteKey] {
					continue
				}
				found = append(found, Finding{
					Pos: im.pkg.Fset.Position(im.obj.Pos()),
					Message: fmt.Sprintf("%s.%s implements %s.%s, but no test of package %s calls %s.%s (compliance-suite)",
						im.pkg.Types.Name(), im.obj.Name(), p.Types.Name(), obj.Name(), im.pkg.Types.Name(), suitePkg, suite),
				})
			}
		}
	}
	sort.Slice(found, func(i, j int) bool {
		a, b := found[i].Pos, found[j].Pos
		if a.Filename != b.Filename {
			return a.Filename < b.Filename
		}
		return a.Line < b.Line
	})
	return found
}

// sealed reports whether it has methods and all of them, embedded ones
// included, are unexported, so no suite in another package could exercise it.
func sealed(it *types.Interface) bool {
	for m := range it.Methods() {
		if m.Exported() {
			return false
		}
	}
	return it.NumMethods() > 0
}

func isDoublePackage(p *packages.Package) bool {
	return strings.HasSuffix(p.PkgPath, "/testsetup/a")
}

// implementations lists the named non-interface types, outside the
// suite packages, whose value or pointer implements iface.
func implementations(plain []*packages.Package, iface *types.Interface, isSuitePackage func(*packages.Package) bool) []impl {
	var impls []impl
	for _, p := range plain {
		if isSuitePackage(p) {
			continue
		}
		for _, name := range p.Types.Scope().Names() {
			obj, ok := p.Types.Scope().Lookup(name).(*types.TypeName)
			if !ok || obj.IsAlias() || types.IsInterface(obj.Type()) {
				continue
			}
			if types.Implements(obj.Type(), iface) || types.Implements(types.NewPointer(obj.Type()), iface) {
				impls = append(impls, impl{obj: obj, pkg: p, double: isDoublePackage(p)})
			}
		}
	}
	return impls
}

func needsSuite(impls []impl) bool {
	real, doubles := 0, 0
	for _, im := range impls {
		if im.double {
			doubles++
		} else {
			real++
		}
	}
	return real >= 2 || (real == 1 && doubles >= 1)
}

func describe(impls []impl) string {
	var names []string
	for _, im := range impls {
		names = append(names, im.pkg.Types.Name()+"."+im.obj.Name())
	}
	return fmt.Sprintf("%d implementations (%s)", len(impls), strings.Join(names, ", "))
}

// findSuite returns the key of the exported func suite in a package
// named suitePkg.
func findSuite(plain []*packages.Package, suitePkg, suite string) (string, bool) {
	for _, p := range plain {
		if p.Types.Name() != suitePkg {
			continue
		}
		if fn, ok := p.Types.Scope().Lookup(suite).(*types.Func); ok {
			return key(fn), true
		}
	}
	return "", false
}

// suiteCalls returns the keys of the functions named *Test in a
// package named *test that the package's _test.go files call.
func suiteCalls(p *packages.Package) map[string]bool {
	calls := map[string]bool{}
	for _, f := range p.Syntax {
		if !strings.HasSuffix(p.Fset.Position(f.Pos()).Filename, "_test.go") {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if fn, ok := p.TypesInfo.Uses[sel.Sel].(*types.Func); ok && fn.Pkg() != nil &&
				strings.HasSuffix(fn.Pkg().Name(), "test") && strings.HasSuffix(fn.Name(), "Test") {
				calls[key(fn)] = true
			}
			return true
		})
	}
	return calls
}

func key(obj types.Object) string {
	return obj.Pkg().Path() + "." + obj.Name()
}
