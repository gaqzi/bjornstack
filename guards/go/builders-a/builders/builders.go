// Package builders is a go/analysis analyzer for b-builders-a
// (guards/go/catalog.md, build order 22; languages/go.md
// builders-a). In a package whose import path ends in /testsetup/a:
//
//   - a method named Build takes no parameters (no *testing.T) and
//     returns a value, not a pointer;
//   - no method of a type that has a Build method, declared or promoted
//     from an embedded type, has a doc comment;
//   - the name of a type that has such a method ends in Builder.
//     Interfaces and aliases are not checked.
//
// Packages elsewhere are skipped.
package builders

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports testsetup/a builder methods that break builders-a.
var Analyzer = &analysis.Analyzer{
	Name: "builders",
	Doc:  "testsetup/a builders: Build() takes nothing and returns a value; types with a Build method are named *Builder and their methods carry no doc comments",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if !strings.HasSuffix(pass.Pkg.Path(), "/testsetup/a") {
		return nil, nil
	}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil {
					checkMethod(pass, d)
				}
			case *ast.GenDecl:
				checkTypeNames(pass, d)
			}
		}
	}
	return nil, nil
}

// checkTypeNames reports the types declared by gd that have a Build method
// and a name not ending in Builder. An alias declares no type, and an
// interface no methods of its own to check.
func checkTypeNames(pass *analysis.Pass, gd *ast.GenDecl) {
	for _, spec := range gd.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok || ts.Assign.IsValid() || strings.HasSuffix(ts.Name.Name, "Builder") {
			continue
		}
		t := pass.TypesInfo.Defs[ts.Name].Type()
		if !types.IsInterface(t) && hasBuildMethod(pass, t) {
			pass.Reportf(ts.Name.Pos(), "b-builders-a: a builder type's name ends in Builder; rename %s (go.md builders-a)", ts.Name.Name)
		}
	}
}

func checkMethod(pass *analysis.Pass, fd *ast.FuncDecl) {
	recv := pass.TypesInfo.Defs[fd.Name].(*types.Func).Signature().Recv()
	if fd.Doc != nil && hasBuildMethod(pass, recv.Type()) {
		pass.Reportf(fd.Doc.Pos(), "b-builders-a: builder method %s has a doc comment; builder methods carry none (go.md builders-a)", fd.Name.Name)
	}
	if fd.Name.Name != "Build" {
		return
	}
	if fd.Type.Params.NumFields() > 0 {
		pass.Reportf(fd.Type.Params.Pos(), "b-builders-a: Build takes parameters; it takes no *testing.T or anything else (go.md builders-a)")
	}
	results := fd.Type.Results
	if results == nil || results.NumFields() != 1 {
		pass.Reportf(fd.Name.Pos(), "b-builders-a: Build returns one value (go.md builders-a)")
		return
	}
	if _, ptr := types.Unalias(pass.TypesInfo.TypeOf(results.List[0].Type)).(*types.Pointer); ptr {
		pass.Reportf(results.List[0].Type.Pos(), "b-builders-a: Build returns a pointer; return a value so each build is independent (go.md builders-a)")
	}
}

// hasBuildMethod reports whether t has a method named Build, whatever its
// signature, declared or promoted from an embedded type.
func hasBuildMethod(pass *analysis.Pass, t types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(t, true, pass.Pkg, "Build")
	_, isMethod := obj.(*types.Func)
	return isMethod
}
