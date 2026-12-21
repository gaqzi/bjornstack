package main

import (
	"go/token"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/gaqzi/bjornstack/guards/go/conv-agreed-deviation/agreeddeviation"
)

// wrapped remembers each analyzer withNolint returned, so wrapping
// one again hands it back.
var wrapped sync.Map

// withNolint returns an analyzer that drops a diagnostic when the line
// of its Pos or of its End carries a nolint comment for a. For most
// analyzers that is a copy keeping a's name, Requires and fact types,
// and a itself is left as it is. An analyzer with fact types is changed
// in place and returned: a copy would register the same facts twice
// next to the original its dependents require. Wrapping an analyzer
// withNolint returned gives it back unchanged.
func withNolint(a *analysis.Analyzer) *analysis.Analyzer {
	if _, ok := wrapped.Load(a); ok {
		return a
	}
	w := a
	if len(a.FactTypes) == 0 {
		copied := *a
		w = &copied
	}
	run := a.Run
	w.Run = func(pass *analysis.Pass) (any, error) {
		report := pass.Report
		lines := nolintLines(pass)
		filtered := *pass
		filtered.Report = func(d analysis.Diagnostic) {
			if !nolinted(pass.Fset, lines, d, a.Name) {
				report(d)
			}
		}
		return run(&filtered)
	}
	wrapped.Store(w, true)
	return w
}

// nolintLines maps each file name and line to the comments on it.
func nolintLines(pass *analysis.Pass) map[string]map[int][]string {
	lines := map[string]map[int][]string{}
	for _, file := range pass.Files {
		name := pass.Fset.File(file.Pos()).Name()
		lines[name] = map[int][]string{}
		for _, group := range file.Comments {
			for _, c := range group.List {
				line := pass.Fset.Position(c.Pos()).Line
				lines[name][line] = append(lines[name][line], c.Text)
			}
		}
	}
	return lines
}

// nolinted reports whether a comment on the line of d's Pos or End
// covers the analyzer called name.
func nolinted(fset *token.FileSet, lines map[string]map[int][]string, d analysis.Diagnostic, name string) bool {
	for _, pos := range []token.Pos{d.Pos, d.End} {
		if !pos.IsValid() {
			continue
		}
		p := fset.Position(pos)
		for _, comment := range lines[p.Filename][p.Line] {
			if nolintCovers(comment, name) {
				return true
			}
		}
	}
	return false
}

// nolintCovers reports whether comment, a line comment's text with its
// slashes, is a bare nolint or a nolint whose linter list holds name or
// "all", which golangci-lint treats as every linter.
func nolintCovers(comment, name string) bool {
	linters, _, ok := agreeddeviation.ParseNolint(comment)
	if !ok {
		return false
	}
	return linters == nil || slices.Contains(linters, strings.ToLower(name)) || slices.Contains(linters, "all")
}
