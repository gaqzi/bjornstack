// Package infracheck finds black-box test packages whose TestMain starts
// no real infrastructure, and tells from a go.mod whether a module has
// infrastructure to start. The same list of infrastructure clients also
// decides which //bs:edge packages conv-role-directives' testhttp checks,
// through IsClient.
//
// Rule: languages/go.md tool-bb-infra (heading "Tooling") and bb-infra
// (heading "Black-box tests"), under convention v-bb-real-infra in
// guards/go/catalog.md ("Conventions that unlock guards"), catalog
// row c-bb-infra-real. Black-box infrastructure starts in TestMain
// through testcontainers-go, or its compose module, only. The other
// half of the convention, no in-process imitation imported under
// internal/test/, is depguard's (.golangci.yml).
package infracheck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
)

// Starter is the import path prefix of the functions that start real
// infrastructure: testcontainers-go and its modules, compose among them.
const Starter = "github.com/testcontainers/testcontainers-go"

// File is one _test.go file of a package.
type File struct {
	Name string
	Src  []byte
}

// Problem is one finding. Line is 0 when it is about the package.
type Problem struct {
	File string
	Line int
	Msg  string
}

// String is "<file>:<line>: <message>", without the line when it is 0.
func (p Problem) String() string {
	if p.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Msg)
	}
	return fmt.Sprintf("%s: %s", p.File, p.Msg)
}

// Check returns the problems in one black-box test package, given its
// _test.go files. TestMain passes when it, or a function of the package
// it calls (directly or through others), uses a name from a Starter
// import.
func Check(files []File) []Problem {
	fset := token.NewFileSet()
	funcs := map[string]*ast.FuncDecl{}
	starters := map[*ast.FuncDecl]map[string]bool{}
	var problems []Problem
	var testMain *ast.FuncDecl
	for _, f := range files {
		parsed, err := parser.ParseFile(fset, f.Name, f.Src, parser.SkipObjectResolution)
		if err != nil {
			problems = append(problems, Problem{f.Name, 0, "does not parse: " + err.Error()})
			continue
		}
		names := starterNames(parsed)
		for _, decl := range parsed.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				continue
			}
			funcs[fn.Name.Name] = fn
			starters[fn] = names
			if fn.Name.Name == "TestMain" {
				testMain = fn
			}
		}
	}
	if len(problems) > 0 {
		return problems
	}
	if testMain == nil {
		return []Problem{{files[0].Name, 0, "black-box test package has no TestMain; start its infrastructure there with testcontainers-go (c-bb-infra-real, languages/go.md bb-infra)"}}
	}
	if !startsInfra(testMain, funcs, starters, map[*ast.FuncDecl]bool{}) {
		pos := fset.Position(testMain.Pos())
		return []Problem{{pos.Filename, pos.Line, "TestMain starts no infrastructure through testcontainers-go or its compose module (c-bb-infra-real, languages/go.md tool-bb-infra)"}}
	}
	return nil
}

// starterNames returns the names a file imports Starter packages as.
func starterNames(f *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || (path != Starter && !strings.HasPrefix(path, Starter+"/")) {
			continue
		}
		name := path[strings.LastIndex(path, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		names[name] = true
	}
	return names
}

// startsInfra reports whether fn uses a Starter name, or calls a
// package function that does.
func startsInfra(fn *ast.FuncDecl, funcs map[string]*ast.FuncDecl, starters map[*ast.FuncDecl]map[string]bool, seen map[*ast.FuncDecl]bool) bool {
	if seen[fn] {
		return false
	}
	seen[fn] = true
	var called []string
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := n.X.(*ast.Ident); ok && starters[fn][id.Name] {
				found = true
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok {
				called = append(called, id.Name)
			}
		}
		return !found
	})
	if found {
		return true
	}
	return slices.ContainsFunc(called, func(name string) bool {
		callee, ok := funcs[name]
		return ok && startsInfra(callee, funcs, starters, seen)
	})
}
