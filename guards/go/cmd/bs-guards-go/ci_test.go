package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCIStatus_Classification(t *testing.T) {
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
			got := ciStatus(tt.results)

			require.Equal(t, tt.want, got, "expected ciStatus for %+v", tt.results)
		})
	}
}

func TestPlanSteps_Selection(t *testing.T) {
	always := []string{
		"tz-matrix", "shuffle", "cmd-layout", "test-sections", "goleak-present",
		"go-fix", "bb-real-infra", "compliance-names", "errors-is-as", "cover-script", "agreed-deviation",
	}
	tests := []struct {
		name  string
		facts projectFacts
		want  []string
	}{
		{
			name:  "a project with none of the conditions runs the always steps",
			facts: projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: false},
			want:  always,
		},
		{
			name:  "a main package adds external-tests",
			facts: projectFacts{HasMain: true, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: false},
			want:  append(append([]string{}, always...), "external-tests"),
		},
		{
			name:  "a flags package adds flag-registry",
			facts: projectFacts{HasMain: false, HasFlagsPackage: true, HasTestDir: false, HasConventionsRecord: false},
			want:  append(append([]string{}, always...), "flag-registry"),
		},
		{
			name:  "a test directory adds test-scope",
			facts: projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: true, HasConventionsRecord: false},
			want:  append(append([]string{}, always...), "test-scope"),
		},
		{
			name:  "a conventions record adds conventions-record",
			facts: projectFacts{HasMain: false, HasFlagsPackage: false, HasTestDir: false, HasConventionsRecord: true},
			want:  append(append([]string{}, always...), "conventions-record"),
		},
		{
			name:  "every condition adds its step in the order external-tests, flag-registry, test-scope, conventions-record",
			facts: projectFacts{HasMain: true, HasFlagsPackage: true, HasTestDir: true, HasConventionsRecord: true},
			want:  append(append([]string{}, always...), "external-tests", "flag-registry", "test-scope", "conventions-record"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps := planSteps(tt.facts, []string{"./..."})
			var got []string
			for _, s := range steps {
				got = append(got, s.Name)
			}

			require.Equal(t, tt.want, got, "expected the step names planSteps picks for %+v", tt.facts)
		})
	}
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

			got, err := findProjectFacts(env, []string{"./..."})

			require.NoError(t, err, "expected the facts of %s", tt.name)
			require.Equal(t, tt.want, got, "expected the facts of the project in %s", dir)
		})
	}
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

	_, err = findProjectFacts(env, []string{"./..."})

	require.ErrorContains(t, err, "invalid go version 'notaversion'", "expected findProjectFacts to quote the go list output when go list fails")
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
