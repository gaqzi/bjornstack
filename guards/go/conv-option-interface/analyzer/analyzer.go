// Package analyzer reports an Option type that is not an interface
// with an apply method, and an exported function that takes an option
// struct last.
//
// Rule: languages/go.md func-options (heading "Go style"): optional
// settings are variadic options, "there are no option structs", and
// they are implemented "as an Option interface with an unexported
// apply(*options) method". With the type name Option fixed and a list
// of option-struct names, both halves are binary checks. Catalog row
// c-func-options, convention v-option-interface.
package analyzer

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports a package-level type named Option that is not an
// interface with an apply (or, for options other packages define,
// Apply) method taking one pointer, and an exported function or
// method whose last parameter is a struct, or a pointer to one, whose
// name ends in one of OptionStructNames.
var Analyzer = &analysis.Analyzer{
	Name: "optioniface",
	Doc:  "reports an Option that is not an interface with apply(*options), and option structs as a last parameter (languages/go.md func-options)",
	Run:  run,
}

// OptionStructNames are the name endings that mark a struct carrying
// one function's optional settings.
var OptionStructNames = []string{"Options", "Opts", "Config", "Params", "Args"}

func run(pass *analysis.Pass) (any, error) {
	if obj, ok := pass.Pkg.Scope().Lookup("Option").(*types.TypeName); ok && !isOptionInterface(obj.Type()) {
		pass.Reportf(obj.Pos(), "Option must be an interface with an unexported apply(*options) method (func-options)")
	}
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() || len(fn.Type.Params.List) == 0 {
				continue
			}
			last := fn.Type.Params.List[len(fn.Type.Params.List)-1]
			if name := optionStruct(pass.TypesInfo.TypeOf(last.Type)); name != "" {
				pass.Reportf(last.Type.Pos(), "%s takes its settings as %s: use variadic Option values with defaults (func-options)", fn.Name.Name, name)
			}
		}
	}
	return nil, nil
}

// isOptionInterface reports an interface with a method apply, or
// Apply, that takes one pointer and returns nothing. go.md allows the
// exported form where other packages define options.
func isOptionInterface(t types.Type) bool {
	iface, ok := t.Underlying().(*types.Interface)
	if !ok {
		return false
	}
	for m := range iface.Methods() {
		if m.Name() != "apply" && m.Name() != "Apply" {
			continue
		}
		sig := m.Signature()
		if sig.Params().Len() != 1 || sig.Results().Len() != 0 {
			return false
		}
		_, isPtr := sig.Params().At(0).Type().(*types.Pointer)
		return isPtr
	}
	return false
}

// optionStruct returns the type's name, with a * for a pointer, when
// it is a named struct whose name ends in an option-struct name.
func optionStruct(t types.Type) string {
	prefix := ""
	if ptr, ok := t.(*types.Pointer); ok {
		t, prefix = ptr.Elem(), "*"
	}
	named, ok := t.(*types.Named)
	if !ok {
		return ""
	}
	if _, isStruct := named.Underlying().(*types.Struct); !isStruct {
		return ""
	}
	for _, suffix := range OptionStructNames {
		if strings.HasSuffix(named.Obj().Name(), suffix) {
			return prefix + named.Obj().Name()
		}
	}
	return ""
}
