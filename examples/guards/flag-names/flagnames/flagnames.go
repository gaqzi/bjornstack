// Package flagnames is a go/analysis analyzer for two catalog rules
// (docs/guards/go-catalog.md, build order 24):
//
//   - b-flag-names: a command-line flag's name is kebab-case
//     (languages/go.md flag-names).
//   - b-flags-in-main: only package main defines flags on the global
//     flag set, through the flag package's functions or flag.CommandLine
//     (languages/go.md coord-globals).
//
// It covers the standard library's flag package, both the package
// functions and the methods of *flag.FlagSet. A FlagSet a library
// builds and hands out is not global state, so its methods are checked
// for names only.
package flagnames

import (
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports flags with names that are not kebab-case, and global
// flags defined outside package main.
var Analyzer = &analysis.Analyzer{
	Name:     "flagnames",
	Doc:      "flag names are kebab-case and only package main defines global flags",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var kebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// nameArg maps each flag-defining function or method to the index of
// its name argument.
var nameArg = map[string]int{
	"Bool": 0, "Duration": 0, "Float64": 0, "Func": 0, "BoolFunc": 0,
	"Int": 0, "Int64": 0, "String": 0, "Uint": 0, "Uint64": 0,
	"BoolVar": 1, "DurationVar": 1, "Float64Var": 1, "IntVar": 1,
	"Int64Var": 1, "StringVar": 1, "TextVar": 1, "UintVar": 1,
	"Uint64Var": 1, "Var": 1,
}

func run(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	inMain := pass.Pkg.Name() == "main"

	insp.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.SelectorExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if !inMain && isFlagObject(pass, n.Sel, "CommandLine") {
				pass.Reportf(n.Pos(), "b-flags-in-main: flag.CommandLine used outside package main; take the value as an argument (go.md coord-globals)")
			}
		case *ast.CallExpr:
			checkCall(pass, n, inMain)
		}
	})
	return nil, nil
}

func checkCall(pass *analysis.Pass, call *ast.CallExpr, inMain bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	idx, ok := nameArg[sel.Sel.Name]
	if !ok {
		return
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "flag" {
		return
	}
	global := fn.Signature().Recv() == nil

	if global && !inMain {
		pass.Reportf(call.Pos(), "b-flags-in-main: flag.%s defines a global flag outside package main; take the value as an argument (go.md coord-globals)", sel.Sel.Name)
	}
	if idx >= len(call.Args) {
		return
	}
	tv, ok := pass.TypesInfo.Types[call.Args[idx]]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return
	}
	if name := constant.StringVal(tv.Value); !kebab.MatchString(name) {
		pass.Reportf(call.Args[idx].Pos(), "b-flag-names: flag name %q is not kebab-case, such as max-retries (go.md flag-names)", name)
	}
}

func isFlagObject(pass *analysis.Pass, id *ast.Ident, name string) bool {
	obj := pass.TypesInfo.Uses[id]
	return obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == "flag" && obj.Name() == name
}
