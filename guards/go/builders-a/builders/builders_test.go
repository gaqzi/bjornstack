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
		{name: "reports doc comments only on the methods of types with a Build method", pkg: "shop/test/a"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), builders.Analyzer, tc.pkg)
		})
	}
}
