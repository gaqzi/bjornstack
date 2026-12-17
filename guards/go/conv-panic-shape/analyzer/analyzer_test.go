package analyzer_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"example.com/guards/conv-panic-shape/analyzer"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), analyzer.Analyzer, "a", "shop/test/a")
}
