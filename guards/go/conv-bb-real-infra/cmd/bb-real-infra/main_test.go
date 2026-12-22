// Which module requirements count as an infrastructure client is in the
// unit tests of infracheck.RequiresClient, and what a TestMain has to
// start is in those of infracheck.Check. This file keeps the happy and
// the unhappy run, plus the lookup of the go.mod on disk, which the
// binary does and no unit test reaches.

package main_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var binary string

func TestMain(m *testing.M) {
	os.Exit(buildAndRun(m))
}

func buildAndRun(m *testing.M) int {
	dir, err := os.MkdirTemp("", "bb-real-infra")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}()
	binary = filepath.Join(dir, "bb-real-infra")
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "go build: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

const (
	cliGoMod     = "module example.com/shop\n\ngo 1.27\n"
	serviceGoMod = cliGoMod + "\nrequire github.com/jackc/pgx/v5 v5.7.0\n"

	testWithoutTestMain = "package orders_test\n\nimport \"testing\"\n\nfunc TestOrders(t *testing.T) {}\n"
	testMainIdle        = "package orders_test\n\nimport \"testing\"\n\nfunc TestMain(m *testing.M) {\n\tm.Run()\n}\n"

	noTestMain = "black-box test package has no TestMain; start its infrastructure there with testcontainers-go (c-bb-infra-real, languages/go.md bb-infra)\n"
	noStart    = "TestMain starts no infrastructure through testcontainers-go or its compose module (c-bb-infra-real, languages/go.md tool-bb-infra)\n"
)

type result struct {
	exitCode    int
	stdout      string
	errsOnGoMod bool
}

// runIn writes files, keyed by slash path, into a fresh directory and
// runs the binary with args from its subdirectory dir.
func runIn(t *testing.T, files map[string]string, dir string, args ...string) result {
	t.Helper()
	tree := t.TempDir()
	for name, content := range files {
		path := filepath.Join(tree, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(t.Context(), binary, args...)
	cmd.Dir = filepath.Join(tree, filepath.FromSlash(dir))
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	got := result{stdout: stdout.String(), errsOnGoMod: strings.Contains(stderr.String(), "go.mod")}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		got.exitCode = exit.ExitCode()
	} else {
		require.NoError(t, err, "expected the binary to run")
	}
	return got
}

func TestBBRealInfra_CLI(t *testing.T) {
	t.Parallel()

	got := runIn(t, map[string]string{
		"go.mod":                              cliGoMod,
		"internal/test/orders/orders_test.go": testWithoutTestMain,
	}, ".", ".")

	require.Equal(t, result{exitCode: 0, stdout: "", errsOnGoMod: false}, got, "expected no report for a module with no infrastructure client")
}

func TestBBRealInfra_Service(t *testing.T) {
	t.Parallel()

	got := runIn(t, map[string]string{
		"go.mod":                              serviceGoMod,
		"internal/test/orders/orders_test.go": testWithoutTestMain,
	}, ".", ".")

	require.Equal(t, result{exitCode: 1, stdout: "internal/test/orders/orders_test.go: " + noTestMain, errsOnGoMod: false}, got, "expected the missing TestMain to be reported")
}

func TestBBRealInfra_GoMod(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		files map[string]string
		dir   string
		args  []string
		want  result
	}{
		{
			name: "a TestMain that starts nothing is reported in a module with a client",
			files: map[string]string{
				"go.mod":                            serviceGoMod,
				"internal/test/orders/main_test.go": testMainIdle,
			},
			dir:  ".",
			args: []string{"."},
			want: result{exitCode: 1, stdout: "internal/test/orders/main_test.go:5: " + noStart, errsOnGoMod: false},
		},
		{
			name: "a TestMain that starts nothing passes in a module without a client",
			files: map[string]string{
				"go.mod":                            cliGoMod,
				"internal/test/orders/main_test.go": testMainIdle,
			},
			dir:  ".",
			args: []string{"."},
			want: result{exitCode: 0, stdout: "", errsOnGoMod: false},
		},
		{
			name: "a black-box package in the root test/ of the old layout is not read",
			files: map[string]string{
				"go.mod":                     serviceGoMod,
				"test/orders/orders_test.go": testWithoutTestMain,
			},
			dir:  ".",
			args: []string{"."},
			want: result{exitCode: 0, stdout: "", errsOnGoMod: false},
		},
		{
			name: "a go.mod above the root counts",
			files: map[string]string{
				"go.mod": serviceGoMod,
				"svc/internal/test/orders/orders_test.go": testWithoutTestMain,
			},
			dir:  ".",
			args: []string{"svc"},
			want: result{exitCode: 1, stdout: "svc/internal/test/orders/orders_test.go: " + noTestMain, errsOnGoMod: false},
		},
		{
			name: "a go.mod above the default root counts",
			files: map[string]string{
				"go.mod": serviceGoMod,
				"svc/internal/test/orders/orders_test.go": testWithoutTestMain,
			},
			dir:  "svc",
			args: nil,
			want: result{exitCode: 1, stdout: "internal/test/orders/orders_test.go: " + noTestMain, errsOnGoMod: false},
		},
		{
			name: "a nearer go.mod without a client wins over a farther one with it",
			files: map[string]string{
				"go.mod":     serviceGoMod,
				"svc/go.mod": cliGoMod,
				"svc/internal/test/orders/orders_test.go": testWithoutTestMain,
			},
			dir:  ".",
			args: []string{"svc"},
			want: result{exitCode: 0, stdout: "", errsOnGoMod: false},
		},
		{
			name: "a nearer go.mod with a client wins over a farther one without it",
			files: map[string]string{
				"go.mod":     cliGoMod,
				"svc/go.mod": serviceGoMod,
				"svc/internal/test/orders/orders_test.go": testWithoutTestMain,
			},
			dir:  ".",
			args: []string{"svc"},
			want: result{exitCode: 1, stdout: "svc/internal/test/orders/orders_test.go: " + noTestMain, errsOnGoMod: false},
		},
		{
			name: "no go.mod at or above the root reports nothing",
			files: map[string]string{
				"internal/test/orders/orders_test.go": testWithoutTestMain,
			},
			dir:  ".",
			args: []string{"."},
			want: result{exitCode: 0, stdout: "", errsOnGoMod: false},
		},
		{
			name: "a go.mod that does not parse is a read error",
			files: map[string]string{
				"go.mod":                              cliGoMod + "\nrequire (\n",
				"internal/test/orders/orders_test.go": testWithoutTestMain,
			},
			dir:  ".",
			args: []string{"."},
			want: result{exitCode: 2, stdout: "", errsOnGoMod: true},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := runIn(t, tc.files, tc.dir, tc.args...)

			require.Equal(t, tc.want, got, "expected the exit code and report to match")
		})
	}
}
