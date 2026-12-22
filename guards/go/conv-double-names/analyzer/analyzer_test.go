package analyzer_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gaqzi/bjornstack/guards/go/conv-double-names/analyzer"
)

func TestAnalyzer(t *testing.T) {
	require.NoError(t, analyzer.Analyzer.Flags.Set("helpers", "NewServer"), "expected the helpers flag to be set")

	analysistest.Run(t, analysistest.TestData(), analyzer.Analyzer, "a", "shop/internal/testsetup/a", "testsetup/a", "shop/legacy/test/a", "test/a", "shop/ledgertest")
}
