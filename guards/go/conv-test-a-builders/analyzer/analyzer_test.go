package analyzer_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/analyzer"
)

func TestAnalyzers(t *testing.T) {
	tests := []struct {
		name     string
		analyzer *analysis.Analyzer
		packages []string
	}{
		{name: "builders exports the builders of a testsetup/a package", analyzer: analyzer.Builders, packages: []string{"facts/internal/testsetup/a", "testsetup/a", "legacy/test/a", "test/a", "plain"}},
		{name: "edgecases reports a builder with no EdgeCases method", analyzer: analyzer.EdgeCases, packages: []string{"shop/internal/testsetup/a", "legacy/test/a", "test/a", "plain"}},
		{name: "wholevalue reports builder literals and field compares in tests", analyzer: analyzer.WholeValue, packages: []string{"shop"}},
		{name: "modifyfields reports a field modified in two tests", analyzer: analyzer.ModifyFields, packages: []string{"shop/modify"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), tc.analyzer, tc.packages...)
		})
	}
}

func TestAll_Names(t *testing.T) {
	var got []string
	for _, a := range analyzer.All {
		got = append(got, a.Name)
	}

	require.Equal(t, []string{"testabuilders", "edgecases", "wholevalue", "modifyfields"}, got,
		"expected no analyzer named builders, which builders-a already uses")
}
