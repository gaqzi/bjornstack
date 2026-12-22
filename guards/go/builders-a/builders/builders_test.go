package builders_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gaqzi/bjornstack/guards/go/builders-a/builders"
)

func TestAnalyzer(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
	}{
		{name: "reports method doc comments and names not ending in Builder only on types with a Build method", pkg: "shop/internal/testsetup/a"},
		{name: "reports nothing in a test/a package of the old layout", pkg: "shop/legacy/test/a"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), builders.Analyzer, tc.pkg)
		})
	}
}
