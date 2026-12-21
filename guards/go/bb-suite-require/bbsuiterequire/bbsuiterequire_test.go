package bbsuiterequire_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gaqzi/bjornstack/guards/go/bb-suite-require/bbsuiterequire"
)

func TestAnalyzer(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
	}{
		{name: "sample of flagged and allowed calls", pkg: "sample"},
		{name: "every name in the assert method list", pkg: "fulllist"},
		{name: "calls through the require and assert package names", pkg: "pkgnames"},
		{name: "call, pointer and value receivers", pkg: "receivers"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), bbsuiterequire.Analyzer, tt.pkg)
		})
	}
}
