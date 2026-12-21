package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
)

func analyzerNames(list []*analysis.Analyzer) []string {
	var names []string
	for _, a := range list {
		names = append(names, a.Name)
	}
	slices.Sort(names)
	return names
}

func TestAnalyzers_Names(t *testing.T) {
	want := []string{
		"bbfileheader", "bbsuiterequire", "builders", "casenames", "chansize", "cleanupnotdefer",
		"coorddoubles", "coordglobals", "coordlogic", "ctxkeys", "ctxretrofit",
		"deferclosewritten", "docidentity", "doublenames", "edgecases", "edgeverb",
		"enumstart", "errattr", "errpointer", "errwrap", "flagnames", "goroutinegroups",
		"ifaceconsumer", "mocktestt", "modifyfields", "notestlogic", "optioniface",
		"panicshape", "pointeridentity", "protocompare", "requireintests", "roles",
		"scrubshape", "siblingdomains", "testabuilders", "testhttp", "testnames",
		"testwrites", "timeunitnames", "tscope", "wholevalue",
	}

	got := analyzerNames(analyzers())

	require.Equal(t, want, got, "expected every guard analyzer once, each under a unique name")
}

func TestAnalyzers_Validate(t *testing.T) {
	err := analysis.Validate(analyzers())

	require.NoError(t, err, "expected analysis.Validate to accept the combined analyzers")
}

func TestAnalyzers_EveryCheckerGuardImported(t *testing.T) {
	mains, err := filepath.Glob("../../*/cmd/*/main.go")
	require.NoError(t, err)
	src, err := os.ReadFile("main.go")
	require.NoError(t, err)
	var missing []string
	for _, m := range mains {
		body, err := os.ReadFile(m)
		require.NoError(t, err)
		if !strings.Contains(string(body), "checker.Main") {
			continue
		}
		module := strings.Split(filepath.ToSlash(m), "/")[2]
		if !strings.Contains(string(src), "github.com/gaqzi/bjornstack/guards/go/"+module+"/") {
			missing = append(missing, module)
		}
	}

	require.Empty(t, missing, "expected main.go to import every guard module whose cmd uses a checker")
}
