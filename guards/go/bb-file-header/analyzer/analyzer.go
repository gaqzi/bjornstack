// Package analyzer reports black-box test files that do not start
// with a header comment set apart from the package clause.
//
// Rule: languages/go.md bb-file-header (heading "Black-box tests"). A
// black-box test file starts with a comment saying where its cases
// went and why the file is small. A blank line separates the comment
// from the package clause, so it is not the package's doc comment.
package analyzer

import (
	"go/ast"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// Analyzer checks the _test.go files of packages whose import path
// matches -pkg, by default any package in or below an internal/test
// directory (the black-box path, bs-o3yj).
var Analyzer = &analysis.Analyzer{
	Name: "bbfileheader",
	Doc:  "reports black-box test files with no header comment set apart from the package clause by a blank line (languages/go.md bb-file-header)",
	Run:  run,
}

var pkgPattern = `(^|/)internal/test(/|$)`

func init() {
	Analyzer.Flags.StringVar(&pkgPattern, "pkg", pkgPattern, "regexp matching the import path of black-box test packages")
}

func run(pass *analysis.Pass) (any, error) {
	re, err := regexp.Compile(pkgPattern)
	if err != nil {
		return nil, err
	}
	if !re.MatchString(strings.TrimSuffix(pass.Pkg.Path(), "_test")) {
		return nil, nil
	}
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		if file.Doc != nil {
			pass.Reportf(file.Doc.Pos(), "the header comment is the package doc comment: put a blank line between it and the package clause (bb-file-header)")
			continue
		}
		if !hasHeader(file) {
			pass.Reportf(file.Package, "black-box test file has no header comment saying where its cases went and why it is small (bb-file-header)")
		}
	}
	return nil, nil
}

// hasHeader reports a comment group before the package clause that is
// not a build constraint. With file.Doc nil, any such group is already
// set apart from the package clause by a blank line.
func hasHeader(file *ast.File) bool {
	for _, group := range file.Comments {
		if group.Pos() > file.Package {
			return false
		}
		if !isBuildConstraint(group) {
			return true
		}
	}
	return false
}

func isBuildConstraint(group *ast.CommentGroup) bool {
	for _, c := range group.List {
		if !strings.HasPrefix(c.Text, "//go:build") && !strings.HasPrefix(c.Text, "// +build") {
			return false
		}
	}
	return true
}
