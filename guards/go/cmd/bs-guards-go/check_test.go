package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLintStatus_Classification(t *testing.T) {
	tests := []struct {
		name string
		vet  toolResult
		lint toolResult
		want int
	}{
		{
			name: "both tools clean exits 0",
			vet:  toolResult{code: 0, output: ""},
			lint: toolResult{code: 0, output: ""},
			want: 0,
		},
		{
			name: "vet findings exit 1",
			vet:  toolResult{code: 1, output: "./tiny.go:6:12: channel buffer is not 0 or 1"},
			lint: toolResult{code: 0, output: ""},
			want: 1,
		},
		{
			name: "golangci-lint findings exit 1",
			vet:  toolResult{code: 0, output: ""},
			lint: toolResult{code: 1, output: "tiny.go:4:6: exported func Add should have comment (revive)"},
			want: 1,
		},
		{
			name: "findings in both tools exit 1",
			vet:  toolResult{code: 1, output: "./tiny.go:6:12: channel buffer is not 0 or 1"},
			lint: toolResult{code: 1, output: "tiny.go:4:6: exported func Add should have comment (revive)"},
			want: 1,
		},
		{
			name: "vet exit code above 1 exits 2",
			vet:  toolResult{code: 2, output: "go: cannot load packages"},
			lint: toolResult{code: 0, output: ""},
			want: 2,
		},
		{
			name: "vet type-check failure reported as a finding exits 2",
			vet:  toolResult{code: 1, output: "vet: ./tiny.go:3:19: expected ')', found '{'"},
			lint: toolResult{code: 0, output: ""},
			want: 2,
		},
		{
			name: "golangci-lint exit code above 1 exits 2",
			vet:  toolResult{code: 0, output: ""},
			lint: toolResult{code: 3, output: "Error: can't load config"},
			want: 2,
		},
		{
			name: "golangci-lint type-check finding exits 2",
			vet:  toolResult{code: 0, output: ""},
			lint: toolResult{code: 1, output: "tiny.go:3:19: expected ')', found '{' (typecheck)"},
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := lintStatus(tt.vet, tt.lint)

			require.Equal(t, tt.want, got, "expected lintStatus for vet %+v and golangci-lint %+v", tt.vet, tt.lint)
		})
	}
}

func TestEmbeddedConfig_HoldsNoBjornstackExamplePaths(t *testing.T) {
	config := string(embeddedConfig)

	require.NotContains(t, config, "guards/go/depguard/", "expected the embedded config to drop the depguard example paths")
	require.NotContains(t, config, "conv-event-store-writer/good/userview", "expected the embedded config to drop the event-store-writer example path")
	require.Contains(t, config, "black-box-no-production-import:", "expected the embedded config to keep the black-box rule")
}

func TestFillModule_GuardsPaths(t *testing.T) {
	tests := []struct {
		name   string
		config string
		module string
		want   string
	}{
		{
			name:   "every occurrence names the project's module",
			config: "- pkg: " + guardsModule + "$\n- pkg: " + guardsModule + "/\n",
			module: "example.com/shop",
			want:   "- pkg: example.com/shop$\n- pkg: example.com/shop/\n",
		},
		{
			name:   "a path below the guards' module moves below the project's",
			config: "- " + guardsModule + "/internal/testsetup/a$\n",
			module: "example.com/shop",
			want:   "- example.com/shop/internal/testsetup/a$\n",
		},
		{
			name:   "the guards' own module path leaves the config unchanged",
			config: "- pkg: " + guardsModule + "$\n- pkg: " + guardsModule + "/\n",
			module: guardsModule,
			want:   "- pkg: " + guardsModule + "$\n- pkg: " + guardsModule + "/\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fillModule([]byte(tt.config), tt.module)

			require.Equal(t, tt.want, string(got), "expected fillModule to fill %s into %q", tt.module, tt.config)
		})
	}
}

// A guards path that ends at the module name would also match a sibling
// such as <module>-tools.
func TestEmbeddedConfig_BoundsEveryGuardsModulePath(t *testing.T) {
	unbounded := regexp.MustCompile(regexp.QuoteMeta(guardsModule) + `([^$/]|$)`)

	config := string(embeddedConfig)

	require.Contains(t, config, guardsModule, "expected the embedded config to name the guards' module")
	require.Empty(t, unbounded.FindAllString(config, -1), "expected every guards module path in the embedded config to be followed by $ or /")
}

func TestFillModule_EmbeddedConfig(t *testing.T) {
	got := string(fillModule(embeddedConfig, "example.com/shop"))

	require.NotContains(t, got, guardsModule, "expected no guards module path left in the filled config")
	require.Contains(t, got, "pkg: example.com/shop$\n", "expected the filled config to deny the project's module root")
	require.Contains(t, got, "pkg: example.com/shop/\n", "expected the filled config to deny the packages below the project's module")
	require.NotContains(t, got, "- example.com/shop/internal/test$\n", "expected no allowance for the black-box test package")
	require.NotContains(t, got, "- example.com/shop/internal/test/\n", "expected no allowance for the packages below the black-box test tree")
	require.Contains(t, got, "example.com/shop/internal/testsetup", "expected the filled config to name the project's test helpers")
	require.NotContains(t, got, "example.com/shop/test", "expected nothing left of the root test tree")
}

// writeTree writes each file, keyed by its slash path, under a new
// temporary directory and returns that directory.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755), "expected to make the directory of %s", name)
		require.NoError(t, os.WriteFile(path, []byte(body), 0o644), "expected to write %s", name)
	}
	return root
}

// moduleOf is the module path of the nearest go.mod at or above dir, read
// as embeddedFor reads it.
func moduleOf(dir string) (string, error) {
	path, content, err := nearestGoMod(dir)
	if err != nil {
		return "", err
	}
	return modulePath(path, content)
}

func TestNearestGoMod_names_the_module(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		dir   string
		want  string
	}{
		{
			name:  "the go.mod in the directory names the module",
			files: map[string]string{"go.mod": "module example.com/shop\n\ngo 1.27\n"},
			dir:   ".",
			want:  "example.com/shop",
		},
		{
			name: "a go.mod above the directory is found",
			files: map[string]string{
				"go.mod":                        "module example.com/shop\n",
				"internal/testsetup/a/order.go": "package a\n",
			},
			dir:  "internal/testsetup/a",
			want: "example.com/shop",
		},
		{
			name: "the nearest of two go.mod files wins",
			files: map[string]string{
				"go.mod":       "module example.com/shop\n",
				"tools/go.mod": "module example.com/shop/tools\n",
			},
			dir:  "tools",
			want: "example.com/shop/tools",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeTree(t, tt.files)

			got, err := moduleOf(filepath.Join(root, tt.dir))

			require.NoError(t, err, "expected the go.mod to be found and read")
			require.Equal(t, tt.want, got, "expected the module path of the nearest go.mod")
		})
	}
}

func TestModulePath_reads_each_form_of_a_module_line(t *testing.T) {
	tests := []struct {
		name  string
		gomod string
		want  string
	}{
		{
			name:  "a quoted module path is unquoted",
			gomod: "module \"example.com/shop\"\n",
			want:  "example.com/shop",
		},
		{
			name:  "a block-form module line names the module",
			gomod: "module (\n\texample.com/shop\n)\n",
			want:  "example.com/shop",
		},
		{
			name:  "a bare name is a module path",
			gomod: "module shop\n",
			want:  "shop",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := modulePath("go.mod", []byte(tt.gomod))

			require.NoError(t, err, "expected modulePath to read %q", tt.gomod)
			require.Equal(t, tt.want, got, "expected the module path of %q", tt.gomod)
		})
	}
}

func TestNearestGoMod_no_go_mod_at_or_above_is_an_error(t *testing.T) {
	root := t.TempDir()

	_, _, err := nearestGoMod(root)

	require.ErrorContains(t, err, "go.mod", "expected the error to name go.mod")
}

func TestModulePath_a_moduleless_go_mod_is_an_error(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name:  "a go.mod without a module line",
			files: map[string]string{"go.mod": "go 1.27\n"},
		},
		{
			name:  "a go.mod with an empty module block",
			files: map[string]string{"go.mod": "module (\n)\n"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeTree(t, tt.files)

			_, err := moduleOf(root)

			require.ErrorContains(t, err, "go.mod", "expected the error to name go.mod")
		})
	}
}

func TestModulePath_an_invalid_path_is_rejected(t *testing.T) {
	tests := []struct {
		name   string
		gomod  string
		quoted string
	}{
		{
			name:   "a newline in the module path is rejected",
			gomod:  "module \"example.com/shop\\nx-injected: true\"\n",
			quoted: `"example.com/shop\nx-injected: true"`,
		},
		{
			name:   "a space in the module path is rejected",
			gomod:  "module \"example.com/the shop\"\n",
			quoted: `"example.com/the shop"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeTree(t, map[string]string{"go.mod": tt.gomod})

			_, err := moduleOf(root)

			require.ErrorContains(t, err, filepath.Join(root, "go.mod"), "expected the error to name the go.mod for %q", tt.gomod)
			require.ErrorContains(t, err, tt.quoted, "expected the error to show the module path quoted for %q", tt.gomod)
		})
	}
}

func TestGuardEnv_sets_GOTMPDIR_for_the_tools_and_this_process(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	// Setenv first, so that the test's end restores what Unsetenv removes.
	t.Setenv("GOTMPDIR", "")
	require.NoError(t, os.Unsetenv("GOTMPDIR"), "expected to unset GOTMPDIR")
	want := filepath.Join(home, ".cache", "go-tmp")

	got, err := guardEnv()

	require.NoError(t, err, "expected the environment of a run of the guards")
	require.Contains(t, got, "GOTMPDIR="+want, "expected the tools' environment to name GOTMPDIR under HOME")
	require.Equal(t, want, os.Getenv("GOTMPDIR"), "expected GOTMPDIR to be set in this process")
}
