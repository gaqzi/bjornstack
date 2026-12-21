package errwrap_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gaqzi/bjornstack/guards/go/ruleguard/errwrap"
)

func TestAnalyzer(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
	}{
		{name: "fmt.Errorf and errors.New format rules", pkg: "errf"},
		{name: "error text compared in testify", pkg: "errtext"},
		{name: "times in a test file", pkg: "timeutc"},
		{name: "times in a test/a package", pkg: "timescope/test/a"},
		{name: "times outside tests", pkg: "timescope/plain"},
		{name: "times in a package whose path only contains /test/a", pkg: "timescope/test/abc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), errwrap.Analyzer, tt.pkg)
		})
	}
}
