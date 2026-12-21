package main

import (
	"errors"
	"go/ast"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

func analyzerNamed(t *testing.T, name string) *analysis.Analyzer {
	t.Helper()

	for _, a := range analyzers() {
		if a.Name == name {
			return a
		}
	}
	t.Fatalf("expected analyzers() to hold %s", name)
	return nil
}

// multiNode reports every function over its whole extent, so the End
// of its diagnostic is the line of the closing brace.
var multiNode = &analysis.Analyzer{
	Name: "multi",
	Doc:  "reports every function from its Pos to its End",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, file := range pass.Files {
			for _, decl := range file.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok {
					pass.Report(analysis.Diagnostic{Pos: fn.Pos(), End: fn.End(), Message: "multi-line node"})
				}
			}
		}
		return nil, nil
	},
}

// needsInspect reports each function using the inspector its Requires
// produces.
var needsInspect = &analysis.Analyzer{
	Name:     "needs",
	Doc:      "reports every function through the inspect result",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		in, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
		if !ok {
			return nil, errors.New("inspect result missing")
		}
		in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
			if fn, ok := n.(*ast.FuncDecl); ok {
				pass.Reportf(n.Pos(), "function %s", fn.Name.Name)
			}
		})
		return nil, nil
	},
}

func TestAnalyzers_NolintSuppressesEnumstart(t *testing.T) {
	a := analyzerNamed(t, "enumstart")

	analysistest.Run(t, analysistest.TestData(), a, "enum")
}

func TestAnalyzers_NolintStaysWhenCalledAgain(t *testing.T) {
	analyzers()
	a := analyzerNamed(t, "enumstart")

	analysistest.Run(t, analysistest.TestData(), a, "enum")
}

func TestWithNolint_ChecksTheEndLineOfTheNode(t *testing.T) {
	a := withNolint(multiNode)

	analysistest.Run(t, analysistest.TestData(), a, "multi")
}

func TestWithNolint_KeepsIdentityAndRequires(t *testing.T) {
	a := withNolint(needsInspect)

	type identity struct {
		Name     string
		Requires []*analysis.Analyzer
	}
	want := identity{Name: "needs", Requires: []*analysis.Analyzer{inspect.Analyzer}}

	require.Equal(t, want, identity{Name: a.Name, Requires: a.Requires}, "expected the wrapped analyzer to keep its name and Requires")
	require.NoError(t, analysis.Validate([]*analysis.Analyzer{a}), "expected the wrapped analyzer to validate")
}

func TestWithNolint_ProvidesRequiredResults(t *testing.T) {
	a := withNolint(needsInspect)

	analysistest.Run(t, analysistest.TestData(), a, "needs")
}

func TestWithNolint_WrappingTwiceStillWorks(t *testing.T) {
	a := withNolint(withNolint(needsInspect))

	analysistest.Run(t, analysistest.TestData(), a, "needs")
}

func TestWithNolint_WrappingTwiceReportsOnce(t *testing.T) {
	a := withNolint(withNolint(multiNode))

	results := analysistest.Run(t, analysistest.TestData(), a, "multi")

	require.Len(t, results, 1, "expected one result for the one package")
	require.Len(t, results[0].Diagnostics, 4, "expected the three unsuppressed diagnostics and the stale nolint, each once")
}

func TestAnalyzers_NolintSuppressesAnalyzerThatRegistersFacts(t *testing.T) {
	a := analyzerNamed(t, "ifaceconsumer")

	analysistest.Run(t, analysistest.TestData(), a, "iface")
}

func TestAnalyzers_NolintStaysOnFactAnalyzerWhenCalledAgain(t *testing.T) {
	analyzers()
	a := analyzerNamed(t, "ifaceconsumer")

	analysistest.Run(t, analysistest.TestData(), a, "iface")
}

func TestAnalyzers_ValidateWithFactAnalyzersHonouringNolint(t *testing.T) {
	require.NoError(t, analysis.Validate(analyzers()), "expected the analyzers to validate")
}

func TestAnalyzers_ReportsStaleNolintNamingTheAnalyzer(t *testing.T) {
	a := analyzerNamed(t, "enumstart")

	analysistest.Run(t, analysistest.TestData(), a, "stale")
}

func TestAnalyzers_NolintSilencesUnderLineDirective(t *testing.T) {
	a := analyzerNamed(t, "enumstart")

	analysistest.Run(t, analysistest.TestData(), a, "linedirective")
}

func TestAnalyzers_NolintSilencesTestwrites(t *testing.T) {
	a := analyzerNamed(t, "testwrites")

	analysistest.Run(t, analysistest.TestData(), a, "writes")
}

func TestNolintCovers(t *testing.T) {
	tests := []struct {
		name    string
		comment string
		want    bool
	}{
		{name: "a bare nolint covers everything", comment: "//nolint", want: true},
		{name: "a bare nolint with a space after the slashes covers everything", comment: "// nolint", want: true},
		{name: "a listed name is covered", comment: "//nolint:enumstart", want: true},
		{name: "a space after the colon is allowed", comment: "//nolint: enumstart", want: true},
		{name: "an uppercase name is lowercased", comment: "//nolint:ENUMSTART", want: true},
		{name: "a name after a spaced comma is covered, with a reason", comment: "//nolint:x ,enumstart // why", want: true},
		{name: "all covers every analyzer", comment: "//nolint:all", want: true},
		{name: "all among other names covers every analyzer", comment: "//nolint:other,all", want: true},
		{name: "a tab after nolint is no separator", comment: "//nolint\t// why", want: false},
		{name: "another linter is not covered", comment: "//nolint:other", want: false},
		{name: "a longer word is no nolint", comment: "//nolintfoo", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := nolintCovers(tc.comment, "enumstart")

			require.Equal(t, tc.want, got, "expected nolintCovers to match golangci-lint's reading of the comment")
		})
	}
}
