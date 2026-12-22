// Package builders is a go/analysis analyzer for b-builders-a
// (guards/go/catalog.md, build order 22; languages/go.md
// builders-a). In a package whose import path ends in /test/a:
//
//   - a method named Build takes no parameters (no *testing.T) and
//     returns a value, not a pointer;
//   - no method of a type that has a Build method, declared or promoted
//     from an embedded type, has a doc comment.
//
// Packages elsewhere are skipped.
package builders

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports test/a builder methods that break builders-a.
var Analyzer = &analysis.Analyzer{
	Name: "builders",
	Doc:  "test/a builders: Build() takes nothing and returns a value; methods of types with Build carry no doc comments",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if !strings.HasSuffix(pass.Pkg.Path(), "/test/a") {
		return nil, nil
	}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil {
				continue
			}
			checkMethod(pass, fd)
		}
	}
	return nil, nil
}

func checkMethod(pass *analysis.Pass, fd *ast.FuncDecl) {
	if fd.Doc != nil && hasBuildMethod(pass, fd) {
		pass.Reportf(fd.Doc.Pos(), "b-builders-a: builder method %s has a doc comment; test/a methods carry none (go.md builders-a)", fd.Name.Name)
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

// hasBuildMethod reports whether the receiver type of fd has a method named
// Build, whatever its signature, declared or promoted from an embedded type.
func hasBuildMethod(pass *analysis.Pass, fd *ast.FuncDecl) bool {
	recv := pass.TypesInfo.Defs[fd.Name].(*types.Func).Signature().Recv()
	obj, _, _ := types.LookupFieldOrMethod(recv.Type(), true, pass.Pkg, "Build")
	_, isMethod := obj.(*types.Func)
	return isMethod
}
