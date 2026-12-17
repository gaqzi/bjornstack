package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// ModifyFields checks the Modify half of catalog row c-builders-states
// (languages/go.md builders-modify): a field that tests set through a
// builder's Modify(func(x *T){ x.F = ... }) in two or more test
// functions of one package, when the builder has no WithF method,
// fails at each such assignment.
var ModifyFields = &analysis.Analyzer{
	Name:     "modifyfields",
	Doc:      "reports a field set through a builder's Modify in two tests with no With* method (c-builders-states)",
	Run:      runModifyFields,
	Requires: []*analysis.Analyzer{Builders},
}

type modifySite struct {
	pos  token.Pos
	test string
}

func runModifyFields(pass *analysis.Pass) (any, error) {
	builders := pass.ResultOf[Builders].(*BuildersResult)
	sites := map[string][]modifySite{}
	builderOf := map[string]Builder{}
	for _, file := range pass.Files {
		if !isTestFile(pass, file) {
			continue
		}
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil || !strings.HasPrefix(fd.Name.Name, "Test") {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Modify" {
					return true
				}
				b, ok := builders.ByBuilder[namedKey(pass.TypesInfo.TypeOf(sel.X))]
				if !ok {
					return true
				}
				for _, arg := range call.Args {
					lit, ok := arg.(*ast.FuncLit)
					if !ok {
						continue
					}
					for field, pos := range assignedFields(pass, lit) {
						key := b.Name + "." + field
						builderOf[key] = b
						for _, p := range pos {
							sites[key] = append(sites[key], modifySite{pos: p, test: fd.Name.Name})
						}
					}
				}
				return true
			})
		}
	}
	for _, key := range slices.Sorted(maps.Keys(sites)) {
		list := sites[key]
		b := builderOf[key]
		field := key[strings.LastIndex(key, ".")+1:]
		if slices.Contains(b.Methods, "With"+field) || distinctTests(list) < 2 {
			continue
		}
		for _, s := range list {
			pass.Reportf(s.pos, "field %s is set through %s.Modify in %d tests: add With%s to the builder (modifyfields)", field, b.Name, distinctTests(list), field)
		}
	}
	return nil, nil
}

// assignedFields returns the fields of the literal's first parameter
// that its body assigns, x.F = ... or x.F.G = ..., by field name.
func assignedFields(pass *analysis.Pass, lit *ast.FuncLit) map[string][]token.Pos {
	out := map[string][]token.Pos{}
	params := lit.Type.Params.List
	if len(params) != 1 || len(params[0].Names) != 1 {
		return out
	}
	param := pass.TypesInfo.Defs[params[0].Names[0]]
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for _, lhs := range as.Lhs {
			if field, ok := fieldOfParam(pass, lhs, param); ok {
				out[field] = append(out[field], lhs.Pos())
			}
		}
		return true
	})
	return out
}

// fieldOfParam walks x.F.G... down to x and returns F when x is param.
func fieldOfParam(pass *analysis.Pass, e ast.Expr, param types.Object) (string, bool) {
	var first string
	for {
		sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
		if !ok {
			break
		}
		first = sel.Sel.Name
		e = sel.X
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	return first, ok && first != "" && pass.TypesInfo.Uses[id] == param
}

func distinctTests(list []modifySite) int {
	seen := map[string]bool{}
	for _, s := range list {
		seen[s.test] = true
	}
	return len(seen)
}
