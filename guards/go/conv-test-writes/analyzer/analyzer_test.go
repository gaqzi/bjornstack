package analyzer_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gaqzi/bjornstack/guards/go/conv-test-writes/analyzer"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), analyzer.Analyzer,
		"a", "scopedflow", "unscopedflow", "flowedges",
		"climbs", "symlinks", "results", "variadic", "funclits", "feedback")
}
