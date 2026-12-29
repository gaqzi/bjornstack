package main

import (
	"debug/buildinfo"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/mod/modfile"
)

func TestStepsStatus_Classification(t *testing.T) {
	tests := []struct {
		name    string
		results []stepResult
		want    int
	}{
		{
			name: "every step clean exits 0",
			results: []stepResult{
				{name: "check", code: 0, output: ""},
				{name: "tz-matrix", code: 0, output: ""},
			},
			want: 0,
		},
		{
			name: "a step with findings exits 1",
			results: []stepResult{
				{name: "check", code: 0, output: ""},
				{name: "tz-matrix", code: 1, output: "b-tz-matrix: tests fail with TZ set to: Pacific/Auckland"},
			},
			want: 1,
		},
		{
			name: "a step with an exit code above 1 exits 2",
			results: []stepResult{
				{name: "check", code: 0, output: ""},
				{name: "goleak-present", code: 2, output: "go list: cannot load packages"},
			},
			want: 2,
		},
		{
			name: "a tool error wins over findings in another step",
			results: []stepResult{
				{name: "check", code: 1, output: "tiny.go:6:9: channel buffer is not 0 or 1 (chan-size)"},
				{name: "shuffle", code: 2, output: "go: build failed"},
			},
			want: 2,
		},
		{
			name:    "no steps exits 0",
			results: nil,
			want:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stepsStatus(tt.results)

			require.Equal(t, tt.want, got, "expected stepsStatus for %+v", tt.results)
		})
	}
}

func TestPlanSteps_Selection(t *testing.T) {
	// The in-process steps are compared without their Findings funcs, which
	// cannot be compared.
	always := []stepSpec{
		{Name: "cmd-layout", Script: "cmd-layout/check.sh", Args: []string{"."}, AtRoot: true},
		{Name: "test-sections", Script: "test-sections/check.sh", Args: []string{"."}, AtRoot: true},
		{Name: "goleak-present", Script: "goleak-present/check.sh", Args: []string{"./a", "./b/..."}},
		{Name: "go-fix", Command: []string{"go", "fix", "-diff", "-atomictypes=false", "./a", "./b/..."}},
		{Name: "bb-real-infra"},
		{Name: "compliance-names"},
		{Name: "errors-is-as"},
		{Name: "cover-script", Script: "conv-cover-script/check.sh", Args: []string{"."}, AtRoot: true},
		{Name: "agreed-deviation"},
	}
	external := stepSpec{Name: "external-tests", Script: "conv-external-tests/check.sh", Args: []string{"./..."}, AtRoot: true, Deadcode: true}
	flags := stepSpec{Name: "flag-registry", Script: "conv-flag-registry/check.sh", Args: []string{"."}, AtRoot: true}
	scope := stepSpec{Name: "test-scope", Script: "conv-test-scope/check.sh", Args: []string{"internal/test"}, AtRoot: true}
	record := stepSpec{Name: "conventions-record"}
	with := func(more ...stepSpec) []stepSpec {
		return append(slices.Clone(always), more...)
	}
	tests := []struct {
		name  string
		facts projectFacts
		want  []stepSpec
	}{
		{
			name:  "a project with none of the conditions runs the always steps",
			facts: projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: false},
			want:  with(),
		},
		{
			name:  "a main package adds external-tests",
			facts: projectFacts{HasMain: true, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: false},
			want:  with(external),
		},
		{
			name:  "a flags package adds flag-registry",
			facts: projectFacts{HasMain: false, HasFlagsPackage: true, HasTestDir: false, HasConventionsRecord: false},
			want:  with(flags),
		},
		{
			name:  "a test directory adds test-scope",
			facts: projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: true, HasConventionsRecord: false},
			want:  with(scope),
		},
		{
			name:  "a conventions record adds conventions-record",
			facts: projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: true},
			want:  with(record),
		},
		{
			name:  "every condition adds its step in the order external-tests, flag-registry, test-scope, conventions-record",
			facts: projectFacts{HasMain: true, HasFlagsPackage: true, HasTestDir: true, HasConventionsRecord: true},
			want:  with(external, flags, scope, record),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			module := wholeModule{root: "/m", patterns: []string{"./..."}}

			got := withoutFindings(planSteps(tt.facts, module, []string{"./a", "./b/..."}, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)))

			require.Equal(t, tt.want, got, "expected the steps planSteps plans for %+v", tt.facts)
		})
	}
}

// withoutFindings is steps with their Findings funcs cleared.
func withoutFindings(steps []stepSpec) []stepSpec {
	for i := range steps {
		steps[i].Findings = nil
	}
	return steps
}

func TestSlowSteps_runs_the_tests_again_over_the_patterns(t *testing.T) {
	want := []stepSpec{
		{Name: "tz-matrix", Script: "tz-matrix/check.sh", Args: []string{"./a", "./b/..."}},
		{Name: "shuffle", Command: []string{"go", "test", "-race", "-shuffle=on", "-count=2", "./a", "./b/..."}},
	}

	got := slowSteps([]string{"./a", "./b/..."})

	require.Equal(t, want, got, "expected slowSteps to plan tz-matrix and shuffle over the patterns")
}

func TestWholeModuleOf_keeps_the_callers_patterns_without_a_go_mod(t *testing.T) {
	t.Chdir(t.TempDir())

	got, hasGoMod, err := wholeModuleOf([]string{"./a/..."})

	require.NoError(t, err, "expected a directory without a go.mod to be no error")
	require.False(t, hasGoMod, "expected no go.mod to be found")
	require.Equal(t, wholeModule{root: ".", patterns: []string{"./a/..."}}, got, "expected the working directory and the caller's patterns")
}

func TestFindProjectFacts_Conditions(t *testing.T) {
	const goMod = "module example.com/tiny\n\ngo 1.27\n"
	tests := []struct {
		name  string
		files map[string]string
		want  projectFacts
	}{
		{
			name:  "a package without any condition has no fact",
			files: map[string]string{"tiny.go": "package tiny\n"},
			want:  projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: false},
		},
		{
			name:  "a main package at the root is a main",
			files: map[string]string{"main.go": "package main\n\nfunc main() {}\n"},
			want:  projectFacts{HasMain: true, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: false},
		},
		{
			name:  "a main package under cmd is a main",
			files: map[string]string{"cmd/app/main.go": "package main\n\nfunc main() {}\n"},
			want:  projectFacts{HasMain: true, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: false},
		},
		{
			name:  "a non-test file under a flags directory is a flags package",
			files: map[string]string{"flags/flags.go": "package flags\n"},
			want:  projectFacts{HasMain: false, HasFlagsPackage: true, HasTestDir: false, HasConventionsRecord: false},
		},
		{
			name:  "a flags directory with only a test file is no flags package",
			files: map[string]string{"flags/flags_test.go": "package flags\n"},
			want:  projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: false},
		},
		{
			name:  "a file under a directory not named flags is no flags package",
			files: map[string]string{"rollout/flagset.go": "package rollout\n"},
			want:  projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: false},
		},
		{
			name:  "an internal/test directory is a test dir",
			files: map[string]string{"internal/test/orders_test.go": "package test\n"},
			want:  projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: true, HasConventionsRecord: false},
		},
		{
			name:  "a conventions record is a conventions record",
			files: map[string]string{".bjornstack/conventions.md": "# Conventions\n"},
			want:  projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: true},
		},
		{
			name: "every condition together sets every fact",
			files: map[string]string{
				"main.go":                      "package main\n\nfunc main() {}\n",
				"flags/flags.go":               "package flags\n",
				"internal/test/orders_test.go": "package test\n",
				".bjornstack/conventions.md":   "# Conventions\n",
			},
			want: projectFacts{HasMain: true, HasFlagsPackage: true, HasTestDir: true, HasConventionsRecord: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeProject(t, dir, goMod, tt.files)
			t.Chdir(dir)
			env, err := toolEnv()
			require.NoError(t, err, "expected the tool environment")

			got, err := findProjectFacts(env, dir, []string{"./..."})

			require.NoError(t, err, "expected the facts of %s", tt.name)
			require.Equal(t, tt.want, got, "expected the facts of the project in %s", dir)
		})
	}
}

func TestFindProjectFacts_looks_at_the_root_not_the_working_directory(t *testing.T) {
	dir := t.TempDir()
	writeProject(t, dir, "module example.com/tiny\n\ngo 1.27\n", map[string]string{
		"main.go":                      "package main\n\nfunc main() {}\n",
		"flags/flags.go":               "package flags\n",
		"internal/test/orders_test.go": "package test\n",
		".bjornstack/conventions.md":   "# Conventions\n",
		"sub/sub.go":                   "package sub\n",
	})
	t.Chdir(filepath.Join(dir, "sub"))
	env, err := toolEnv()
	require.NoError(t, err, "expected the tool environment")

	got, err := findProjectFacts(env, dir, []string{"./..."})

	require.NoError(t, err, "expected the facts of the project at its root")
	require.Equal(t, projectFacts{HasMain: true, HasFlagsPackage: true, HasTestDir: true, HasConventionsRecord: true}, got, "expected the facts of the whole module from sub")
}

func TestProjectFactsFrom_Rules(t *testing.T) {
	tests := []struct {
		name         string
		packageNames []string
		entries      []string
		want         projectFacts
	}{
		{
			name:         "nothing found sets no fact",
			packageNames: nil,
			entries:      nil,
			want:         projectFacts{},
		},
		{
			name:         "a main among the package names is a main",
			packageNames: []string{"tiny", "main", "orders"},
			entries:      nil,
			want:         projectFacts{HasMain: true},
		},
		{
			name:         "package names without main are no main",
			packageNames: []string{"tiny", "mainframe"},
			entries:      nil,
			want:         projectFacts{},
		},
		{
			name:         "an internal/test directory is a test dir",
			packageNames: nil,
			entries:      []string{"internal/", "internal/test/", "internal/test/orders_test.go"},
			want:         projectFacts{HasTestDir: true},
		},
		{
			name:         "a plain file named internal/test is no test dir",
			packageNames: nil,
			entries:      []string{"internal/", "internal/test"},
			want:         projectFacts{},
		},
		{
			name:         "the root test directory of the old layout is no test dir",
			packageNames: nil,
			entries:      []string{"test/", "test/orders_test.go"},
			want:         projectFacts{},
		},
		{
			name:         "a non-test file under flags is a flags package",
			packageNames: nil,
			entries:      []string{"flags/", "flags/flags.go"},
			want:         projectFacts{HasFlagsPackage: true},
		},
		{
			name:         "a flags package nested deeper is a flags package",
			packageNames: nil,
			entries:      []string{"internal/", "internal/flags/", "internal/flags/flags.go"},
			want:         projectFacts{HasFlagsPackage: true},
		},
		{
			name:         "a directory whose name only ends in flags is no flags package",
			packageNames: nil,
			entries:      []string{"myflags/", "myflags/x.go"},
			want:         projectFacts{},
		},
		{
			name:         "a flags directory with only a test file is no flags package",
			packageNames: nil,
			entries:      []string{"flags/", "flags/flags_test.go"},
			want:         projectFacts{},
		},
		{
			name:         "a flags directory with only a non-go file is no flags package",
			packageNames: nil,
			entries:      []string{"flags/", "flags/README.md"},
			want:         projectFacts{},
		},
		{
			name:         "a go file under a directory not named flags is no flags package",
			packageNames: nil,
			entries:      []string{"rollout/", "rollout/flagset.go"},
			want:         projectFacts{},
		},
		{
			name:         "a vendored flags package is no flags package",
			packageNames: nil,
			entries:      []string{"vendor/", "vendor/example.com/", "vendor/example.com/lib/", "vendor/example.com/lib/flags/", "vendor/example.com/lib/flags/flags.go"},
			want:         projectFacts{},
		},
		{
			name:         "a flags package under node_modules is no flags package",
			packageNames: nil,
			entries:      []string{"node_modules/", "node_modules/x/", "node_modules/x/flags/", "node_modules/x/flags/flags.go"},
			want:         projectFacts{},
		},
		{
			name:         "a flags package under a hidden directory is no flags package",
			packageNames: nil,
			entries:      []string{".hidden/", ".hidden/flags/", ".hidden/flags/flags.go"},
			want:         projectFacts{},
		},
		{
			name:         "a flags package beside a vendored one is a flags package",
			packageNames: nil,
			entries:      []string{"vendor/", "vendor/example.com/", "vendor/example.com/lib/", "vendor/example.com/lib/flags/", "vendor/example.com/lib/flags/flags.go", "flags/", "flags/flags.go"},
			want:         projectFacts{HasFlagsPackage: true},
		},
		{
			name:         "every condition together sets every fact the pure rules decide",
			packageNames: []string{"main"},
			entries:      []string{"flags/", "flags/flags.go", "internal/", "internal/test/", "internal/test/orders_test.go"},
			want:         projectFacts{HasMain: true, HasFlagsPackage: true, HasTestDir: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := projectFactsFrom(tt.packageNames, tt.entries)

			require.Equal(t, tt.want, got, "expected the facts of names %v and entries %v", tt.packageNames, tt.entries)
		})
	}
}

func TestSkippedDir_Names(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want bool
	}{
		{name: "a dot directory is skipped", dir: ".git", want: true},
		{name: "vendor is skipped", dir: "vendor", want: true},
		{name: "node_modules is skipped", dir: "node_modules", want: true},
		{name: "an ordinary directory is not skipped", dir: "src", want: false},
		{name: "a name merely starting with vendor is not skipped", dir: "vendored", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := skippedDir(tt.dir)

			require.Equal(t, tt.want, got, "expected skippedDir(%q)", tt.dir)
		})
	}
}

func TestFindProjectFacts_GoListFailure(t *testing.T) {
	dir := t.TempDir()
	writeProject(t, dir, "module example.com/tiny\n\ngo notaversion\n", map[string]string{
		"main.go": "package main\n\nfunc main() {}\n",
	})
	t.Chdir(dir)
	env, err := toolEnv()
	require.NoError(t, err, "expected the tool environment")

	_, err = findProjectFacts(env, dir, []string{"./..."})

	require.ErrorContains(t, err, "invalid go version 'notaversion'", "expected findProjectFacts to quote the go list output when go list fails")
}

func TestTidyStatus_Classification(t *testing.T) {
	tests := []struct {
		name   string
		code   int
		stdout string
		want   int
	}{
		{name: "a tidy module is clean", code: 0, stdout: "", want: 0},
		{
			name:   "exit 1 with a go.mod diff is a finding",
			code:   1,
			stdout: "diff current/go.mod tidy/go.mod\n--- current/go.mod\n+++ tidy/go.mod\n",
			want:   1,
		},
		{
			name:   "exit 1 with a go.sum diff is a finding",
			code:   1,
			stdout: "diff current/go.sum tidy/go.sum\n--- current/go.sum\n+++ tidy/go.sum\n",
			want:   1,
		},
		{name: "exit 1 without a diff is a failure", code: 1, stdout: "", want: 2},
		{name: "exit 1 with other output than a diff is a failure", code: 1, stdout: "go: finding module for package example.org/nowhere/pkg\n", want: 2},
		{name: "an exit code above 1 is a failure", code: 2, stdout: "", want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tidyStatus(tt.code, tt.stdout)

			require.Equal(t, tt.want, got, "expected tidyStatus(%d, %q)", tt.code, tt.stdout)
		})
	}
}

// The go.mod files of a module tiny that may import a local dep.
const (
	bareGoMod = "module example.com/tiny\n\ngo 1.27\n"
	tidyGoMod = bareGoMod + "\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ./dep\n"
	// wrongGoMod marks the imported dep // indirect.
	wrongGoMod = bareGoMod + "\nrequire example.com/dep v0.0.0 // indirect\n\nreplace example.com/dep => ./dep\n"
	depImport  = "import _ \"example.com/dep\"\n"
)

// depFiles is the local dep and the package tiny, with more added.
func depFiles(more map[string]string) map[string]string {
	files := map[string]string{
		"dep/go.mod": "module example.com/dep\n\ngo 1.27\n",
		"dep/dep.go": "package dep\n",
		"tiny.go":    "package tiny\n",
	}
	maps.Copy(files, more)
	return files
}

// tidyEnv makes dir the working directory and returns the tools'
// environment there, offline and with goflags as GOFLAGS.
func tidyEnv(t *testing.T, dir, goflags string) []string {
	t.Helper()

	t.Chdir(dir)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", goflags)
	env, err := toolEnv()
	require.NoError(t, err, "expected the tool environment")
	return env
}

func TestGoModTidyStep_TidyModule(t *testing.T) {
	dir := t.TempDir()
	writeProject(t, dir, tidyGoMod, depFiles(map[string]string{"tiny_test.go": "package tiny_test\n\n" + depImport}))
	env := tidyEnv(t, dir, "-mod=readonly")
	before := moduleFiles(t, dir)

	got := goModTidyStep(env)

	require.Equal(t, stepResult{name: "go-mod-tidy", code: 0, output: ""}, got, "expected go-mod-tidy to be silent on a tidy module")
	require.Equal(t, before, moduleFiles(t, dir), "expected go-mod-tidy to leave go.mod and go.sum unchanged")
}

func TestGoModTidyStep_FindingsAndFailures(t *testing.T) {
	const indirectDiff = "-require example.com/dep v0.0.0 // indirect\n+require example.com/dep v0.0.0\n"
	const noModule = "cannot find module providing package example.org/nowhere/pkg"
	testImport := depFiles(map[string]string{"tiny_test.go": "package tiny_test\n\n" + depImport})
	unprovided := map[string]string{
		"tiny.go":      "package tiny\n",
		"tiny_test.go": "package tiny_test\n\nimport _ \"example.org/nowhere/pkg\"\n",
	}
	tests := []struct {
		name       string
		goMod      string
		files      map[string]string
		runIn      string
		goflags    string
		wantCode   int
		wantOutput string
	}{
		{
			name:       "a wrong // indirect on a requirement a test file imports is a finding showing the diff",
			goMod:      wrongGoMod,
			files:      testImport,
			runIn:      ".",
			goflags:    "-mod=readonly",
			wantCode:   1,
			wantOutput: indirectDiff,
		},
		{
			name:       "a wrong // indirect on a requirement a source file imports is a finding showing the diff",
			goMod:      wrongGoMod,
			files:      depFiles(map[string]string{"db.go": "package tiny\n\n" + depImport}),
			runIn:      ".",
			goflags:    "-mod=readonly",
			wantCode:   1,
			wantOutput: indirectDiff,
		},
		{
			name:       "a wrong // indirect on a requirement a file under a build tag imports is a finding showing the diff",
			goMod:      wrongGoMod,
			files:      depFiles(map[string]string{"db_integration.go": "//go:build integration\n\npackage tiny\n\n" + depImport}),
			runIn:      ".",
			goflags:    "-mod=readonly",
			wantCode:   1,
			wantOutput: indirectDiff,
		},
		{
			name:       "a run below the module root checks the go.mod above",
			goMod:      wrongGoMod,
			files:      depFiles(map[string]string{"tiny_test.go": "package tiny_test\n\n" + depImport, "sub/sub.go": "package sub\n"}),
			runIn:      "sub",
			goflags:    "-mod=readonly",
			wantCode:   1,
			wantOutput: indirectDiff,
		},
		{
			name:  "an untidy go.sum is a finding showing the diff",
			goMod: bareGoMod,
			files: map[string]string{
				"tiny.go": "package tiny\n",
				"go.sum":  "example.com/gone v1.0.0/go.mod h1:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU=\n",
			},
			runIn:      ".",
			goflags:    "-mod=readonly",
			wantCode:   1,
			wantOutput: "diff current/go.sum tidy/go.sum",
		},
		{
			name:       "a go.mod that does not parse is a failure showing go's message",
			goMod:      "module example.com/tiny\n\ngo notaversion\n",
			files:      map[string]string{"tiny.go": "package tiny\n"},
			runIn:      ".",
			goflags:    "-mod=readonly",
			wantCode:   2,
			wantOutput: "invalid go version 'notaversion'",
		},
		{
			name:       "a package no module provides is a failure showing go's message",
			goMod:      bareGoMod,
			files:      unprovided,
			runIn:      ".",
			goflags:    "-mod=readonly",
			wantCode:   2,
			wantOutput: noModule,
		},
		{
			name:       "-e in GOFLAGS does not pass over a package no module provides",
			goMod:      bareGoMod,
			files:      unprovided,
			runIn:      ".",
			goflags:    "-e",
			wantCode:   2,
			wantOutput: noModule,
		},
		{
			name:       "-modfile in GOFLAGS does not check another file than go.mod",
			goMod:      wrongGoMod,
			files:      depFiles(map[string]string{"tiny_test.go": "package tiny_test\n\n" + depImport, "tidy.mod": tidyGoMod}),
			runIn:      ".",
			goflags:    "-modfile=tidy.mod",
			wantCode:   1,
			wantOutput: indirectDiff,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeProject(t, dir, tt.goMod, tt.files)
			env := tidyEnv(t, filepath.Join(dir, tt.runIn), tt.goflags)
			before := moduleFiles(t, dir)

			got := goModTidyStep(env)

			require.Equal(t, tt.wantCode, got.code, "expected the exit code of go-mod-tidy, output: %s", got.output)
			require.Contains(t, got.output, tt.wantOutput, "expected the output of go-mod-tidy")
			require.Equal(t, before, moduleFiles(t, dir), "expected go-mod-tidy to leave go.mod and go.sum unchanged")
		})
	}
}

func TestGoModTidyStep_GoCannotStart(t *testing.T) {
	dir := t.TempDir()
	writeProject(t, dir, bareGoMod, map[string]string{"tiny.go": "package tiny\n"})
	env := tidyEnv(t, dir, "-mod=readonly")
	t.Setenv("PATH", t.TempDir())

	got := goModTidyStep(env)

	require.Equal(t, 2, got.code, "expected go-mod-tidy to fail without go, output: %s", got.output)
	require.Contains(t, got.output, "running go mod tidy -diff", "expected go-mod-tidy to say what it could not run")
}

// otherTools makes a project require its own golang.org/x/tools, a local
// stand-in, so a build from the project's module shows as a replaced
// module.
const otherTools = "\nrequire golang.org/x/tools v0.1.0\n\nreplace golang.org/x/tools => ./tools\n"

// toolsStandIn is a project's files with that stand-in.
func toolsStandIn() map[string]string {
	return map[string]string{
		"tiny.go":                    "package tiny\n",
		"tools/go.mod":               "module golang.org/x/tools\n\ngo 1.27\n",
		"tools/cmd/deadcode/main.go": "package main\n\nfunc main() {}\n",
	}
}

func TestBuildDeadcode_builds_the_pinned_version(t *testing.T) {
	tests := []struct {
		name    string
		goflags string
	}{
		{name: "a project requiring another golang.org/x/tools gets the pinned one", goflags: ""},
		{name: "-mod=vendor in GOFLAGS does not stop the pinned one being built", goflags: "-mod=vendor"},
	}
	pinned := debug.Module{Path: "golang.org/x/tools", Version: requiredVersion(t, "../../go.mod", "golang.org/x/tools")}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeProject(t, dir, bareGoMod+otherTools, toolsStandIn())
			env := tidyEnv(t, dir, tt.goflags)
			before := moduleFiles(t, dir)

			binary, err := buildDeadcode(env, t.TempDir())

			require.NoError(t, err, "expected deadcode to be built")
			requireBuiltFrom(t, binary, "golang.org/x/tools/cmd/deadcode", pinned)
			require.Equal(t, before, moduleFiles(t, dir), "expected the build to leave go.mod and go.sum unchanged")
		})
	}
}

func TestBuildDeadcode_a_project_in_a_workspace_gets_the_pinned_version(t *testing.T) {
	pinned := debug.Module{Path: "golang.org/x/tools", Version: requiredVersion(t, "../../go.mod", "golang.org/x/tools")}
	dir := t.TempDir()
	files := toolsStandIn()
	files["go.work"] = "go 1.27\n\nuse .\n"
	writeProject(t, dir, bareGoMod+otherTools, files)
	env := append(tidyEnv(t, dir, ""), "GOWORK="+filepath.Join(dir, "go.work"))
	before := moduleFiles(t, dir)

	binary, err := buildDeadcode(env, t.TempDir())

	require.NoError(t, err, "expected deadcode to be built")
	requireBuiltFrom(t, binary, "golang.org/x/tools/cmd/deadcode", pinned)
	require.Equal(t, before, moduleFiles(t, dir), "expected the build to leave go.mod and go.sum unchanged")
}

// requiredVersion is the version of module that the go.mod file requires.
func requiredVersion(t *testing.T, goMod, module string) string {
	t.Helper()

	body, err := os.ReadFile(goMod)
	require.NoError(t, err, "expected %s to be read", goMod)
	file, err := modfile.Parse(goMod, body, nil)
	require.NoError(t, err, "expected %s to parse", goMod)
	i := slices.IndexFunc(file.Require, func(r *modfile.Require) bool { return r.Mod.Path == module })
	require.GreaterOrEqual(t, i, 0, "expected %s to require %s", goMod, module)
	return file.Require[i].Mod.Version
}

// requireBuiltFrom checks that binary is the command pkg of the module
// want, at want's version and with its replacement, if any.
func requireBuiltFrom(t *testing.T, binary, pkg string, want debug.Module) {
	t.Helper()

	info, err := buildinfo.ReadFile(binary)
	require.NoError(t, err, "expected the build information of %s", binary)
	require.Equal(t, pkg, info.Path, "expected the command built")
	got := info.Main
	got.Sum = ""
	require.Equal(t, want, got, "expected the module %s was built from", pkg)
}

// moduleFiles reads go.mod and go.sum in dir; a missing file has no key.
func moduleFiles(t *testing.T, dir string) map[string]string {
	t.Helper()

	files := map[string]string{}
	for _, name := range []string{"go.mod", "go.sum"} {
		body, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		require.NoError(t, err, "expected %s to be read", name)
		files[name] = string(body)
	}
	return files
}

// writeProject writes go.mod and files, keyed by their path under dir.
func writeProject(t *testing.T, dir, goMod string, files map[string]string) {
	t.Helper()

	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o644), "expected go.mod to be written")
	for name, body := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755), "expected the directory of %s", name)
		require.NoError(t, os.WriteFile(path, []byte(body), 0o644), "expected %s to be written", name)
	}
}
