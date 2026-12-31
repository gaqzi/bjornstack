package gomagi_test

import (
	"encoding/json/v2"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/sandbox"
	"github.com/gaqzi/bjornstack/bs/internal/testsetup"
)

// seen is what the pinned gomagi reports of one mutant, decoded apart from
// the package under test.
type seen struct {
	File, Mutator, Replacement, Status string
	Line, Column                       int
}

// pinnedReport runs the gomagi on PATH, the one bjornstack's flake pins in
// its dev shell, on a module with a new file that git does not track yet.
// The committed file calc.go has a line no test runs.
func pinnedReport(t *testing.T) (sources map[string]string, mutants []seen) {
	t.Helper()
	repo := testsetup.NewRepo(t)
	repo.Write("go.mod", "module example.com/calc\n\ngo 1.27\n")
	repo.Write("calc.go", "package calc\n\nfunc Unused(a int) bool { return a > 1 }\n")
	repo.Commit()
	repo.Write("new.go", newSource)
	repo.Write("new_test.go", newTest)

	data, _, err := gomagi.Report(t.Context(), sandbox.New("bwrap").Run, "gomagi", repo.Path("."))
	require.NoError(t, err, "setup: run gomagi")
	var report struct {
		Files map[string]struct {
			Source  string `json:"source"`
			Mutants []struct {
				MutatorName string `json:"mutatorName"`
				Replacement string `json:"replacement"`
				Location    struct {
					Start struct {
						Line   int `json:"line"`
						Column int `json:"column"`
					} `json:"start"`
				} `json:"location"`
				Status string `json:"status"`
			} `json:"mutants"`
		} `json:"files"`
	}
	require.NoError(t, json.Unmarshal(data, &report), "expected the report to be of this form")
	sources = map[string]string{}
	for name, f := range report.Files {
		sources[name] = f.Source
		for _, m := range f.Mutants {
			mutants = append(mutants, seen{
				File: name, Mutator: m.MutatorName, Replacement: m.Replacement, Status: m.Status,
				Line: m.Location.Start.Line, Column: m.Location.Start.Column,
			})
		}
	}

	return sources, mutants
}

const newSource = `package calc

func Big(n int) bool {
	return n > 100
}

func Count(n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total++
	}
	return total
}

// With * for +, the two cases are the same and this does not compile.
func Name(n int) int {
	switch n {
	case 1:
		return 1
	case 1 + 1:
		return 2
	}
	return 0
}

func Never(n int) int {
	return n + 1
}
`

const newTest = `package calc_test

import (
	"testing"

	"example.com/calc"
)

func TestNew(t *testing.T) {
	if calc.Big(1) || calc.Count(3) != 3 || calc.Name(2) != 2 {
		t.Error("wrong")
	}
}
`

// statusesOf returns each status among the mutants once, sorted.
func statusesOf(mutants []seen) []string {
	statuses := map[string]bool{}
	for _, m := range mutants {
		statuses[m.Status] = true
	}

	return slices.Sorted(maps.Keys(statuses))
}

// untestedChange is a repository with a module whose package calc, which
// package other imports, has a new function that no test of calc runs.
func untestedChange(t *testing.T, otherTest string) *testsetup.Repo {
	t.Helper()
	repo := testsetup.NewRepo(t)
	repo.Write("go.mod", "module example.com/m\n\ngo 1.27\n")
	repo.Write("calc/calc.go", "package calc\n")
	repo.Write("other/other.go", "package other\n\nimport _ \"example.com/m/calc\"\n")
	repo.Write("other/other_test.go", otherTest)
	repo.Commit()
	repo.Write("calc/calc.go", "package calc\n\nfunc Big(n int) bool { return n > 100 }\n")

	return repo
}

func TestReport_names_the_packages_whose_tests_the_pinned_gomagi_left_out(t *testing.T) {
	cases := []struct {
		name, otherTest string
	}{
		{
			name:      "when they fail",
			otherTest: "package other\n\nimport \"testing\"\n\nfunc " + "TestOther(t *testing.T) { t.Fail() }\n",
		},
		{name: "when they do not compile", otherTest: "package other\n\nvar broken int = \"\"\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := untestedChange(t, c.otherTest)

			report, notRun, err := gomagi.Report(t.Context(), sandbox.New("bwrap").Run, "gomagi", repo.Path("."))

			require.NoError(t, err)
			require.Contains(t, string(report), "calc/calc.go", "expected calc's mutants to be reported still")
			require.Equal(t, []string{"example.com/m/other"}, notRun, "expected other's package to be named once")
		})
	}
}

func TestReport_of_the_pinned_gomagi_names_an_embedded_file_that_is_not_built(t *testing.T) {
	repo := untestedChange(t, "package other\n")
	repo.Write("calc/embed.go", "package calc\n\nimport _ \"embed\"\n\n//go:embed app.js\nvar app string\n")

	_, _, err := gomagi.Report(t.Context(), sandbox.New("bwrap").Run, "gomagi", repo.Path("."))

	var failed *gomagi.RunError
	require.ErrorAs(t, err, &failed)
	require.Contains(t, failed.Error(), "app.js", "expected the missing file to be named")
}

func TestReport_of_the_pinned_gomagi_holds_what_bs_mutate_reads(t *testing.T) {
	sources, mutants := pinnedReport(t)

	require.Equal(t, map[string]string{"new.go": newSource}, sources,
		"expected the untracked file alone, by its path from the module's root, with its source")
	require.Equal(t, []string{"CompileError", "Killed", "NoCoverage", "Survived", "Timeout"},
		statusesOf(mutants), "expected the five statuses under these names")
	require.Contains(t, mutants, seen{
		File: "new.go", Line: 4, Column: 11, Mutator: "CONDITIONALS_BOUNDARY", Replacement: ">=", Status: "Survived",
	}, "expected a mutant's mutatorName, replacement, location and status")
}
