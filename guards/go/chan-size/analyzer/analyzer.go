// Package analyzer reports buffered channels whose size carries no
// comment.
//
// Rule: languages/go.md chan-size (heading "Go style"). A channel is
// unbuffered or has a buffer of one. Any other size carries a comment
// saying how the size was chosen, what keeps the channel from filling
// under load, and what its writers do when it is full.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports make(chan T, n) where n is not the constant 0 or 1
// and no comment ends on the line above the call or sits on its line.
var Analyzer = &analysis.Analyzer{
	Name: "chansize",
	Doc:  "reports channel buffers other than 0 or 1 with no comment on the size (languages/go.md chan-size)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		commented := commentLines(pass.Fset, file)
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !isChanMake(pass, call) || len(call.Args) < 2 {
				return true
			}
			if isZeroOrOne(pass, call.Args[1]) {
				return true
			}
			start := pass.Fset.Position(call.Pos()).Line
			end := pass.Fset.Position(call.End()).Line
			if commented[start-1] || commented[start] || commented[end] {
				return true
			}
			pass.Reportf(call.Pos(), "channel buffer is not 0 or 1: add a comment on how the size was chosen and what writers do when it is full (chan-size)")
			return true
		})
	}
	return nil, nil
}

// commentLines marks the lines a comment group ends on, and the lines
// a comment starts on, so both a comment above and a trailing comment
// count. An analysistest expectation ("// want ...") is not a comment
// on the size: without this, the expectation on a reported line would
// itself silence the report it expects.
func commentLines(fset *token.FileSet, file *ast.File) map[int]bool {
	lines := map[int]bool{}
	for _, group := range file.Comments {
		var kept []*ast.Comment
		for _, c := range group.List {
			if !isExpectation(c.Text) {
				kept = append(kept, c)
			}
		}
		if len(kept) == 0 {
			continue
		}
		lines[fset.Position(kept[len(kept)-1].End()).Line] = true
		for _, c := range kept {
			lines[fset.Position(c.Pos()).Line] = true
		}
	}
	return lines
}

func isExpectation(text string) bool {
	text = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(text, "//"), "/*"))
	return strings.HasPrefix(text, "want ")
}

func isChanMake(pass *analysis.Pass, call *ast.CallExpr) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	if _, ok := pass.TypesInfo.Uses[id].(*types.Builtin); !ok || id.Name != "make" {
		return false
	}
	_, ok = pass.TypesInfo.TypeOf(call.Args[0]).Underlying().(*types.Chan)
	return ok
}

func isZeroOrOne(pass *analysis.Pass, size ast.Expr) bool {
	value := pass.TypesInfo.Types[size].Value
	if value == nil {
		return false
	}
	n, exact := constant.Int64Val(constant.ToInt(value))
	return exact && (n == 0 || n == 1)
}
