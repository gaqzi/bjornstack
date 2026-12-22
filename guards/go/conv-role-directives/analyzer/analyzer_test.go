package analyzer_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/analyzer"
)

func TestAnalyzers(t *testing.T) {
	tests := []struct {
		name     string
		analyzer *analysis.Analyzer
		packages []string
	}{
		{name: "roles reads every directive form and exports facts", analyzer: analyzer.Roles, packages: []string{"roles", "order"}},
		{name: "edgeverb checks the verb on both sides of the edge", analyzer: analyzer.EdgeVerb, packages: []string{"edge", "above"}},
		{name: "coordlogic allows only err and ok branches", analyzer: analyzer.CoordLogic, packages: []string{"coordlogic"}},
		{name: "coordglobals allows sentinels and metrics", analyzer: analyzer.CoordGlobals, packages: []string{"coordglobals"}},
		{name: "coorddoubles checks fields and test constructor arguments", analyzer: analyzer.CoordDoubles, packages: []string{"coorddoubles"}},
		{name: "testhttp checks handler and edge tests", analyzer: analyzer.TestHTTP, packages: []string{"web", "internal/test/web", "handlers/internal/test/web", "handlers/legacy/test/web", "edgefake", "edgeserved", "edgefile"}},
		{name: "siblingdomains reads the imported package's fact", analyzer: analyzer.SiblingDomains, packages: []string{"shop"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), tc.analyzer, tc.packages...)
		})
	}
}

// A directory with its own go.mod is loaded in module mode, which gives
// the pass a module path.
func TestEdgeVerb_InAModule(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "edgemod"), analyzer.EdgeVerb, "./...")
}

// Some drivers leave pass.Module nil; analysistest never does, so the
// copy of the analyzer clears it.
func TestEdgeVerb_WithoutAModule(t *testing.T) {
	noModule := *analyzer.EdgeVerb
	noModule.Run = func(pass *analysis.Pass) (any, error) {
		pass.Module = nil
		return analyzer.EdgeVerb.Run(pass)
	}

	analysistest.Run(t, analysistest.TestData(), &noModule, "edge")
}
