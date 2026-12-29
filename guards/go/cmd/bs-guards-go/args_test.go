package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// keysSource is a file that go fix rewrites: interface{} to any.
const keysSource = `package shop

// Keys counts the keys of m.
func Keys(m map[string]interface{}) int { return len(m) }
`

// chdirFixableProject makes a module holding keysSource the working
// directory, with a golangci-lint that finds nothing, and returns the path
// of that file.
func chdirFixableProject(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte("#!/bin/sh\n"), 0o755), "expected to write a golangci-lint")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	// The guards set GOTMPDIR in this process; this restores it.
	t.Setenv("GOTMPDIR", os.Getenv("GOTMPDIR"))
	chdirProject(t, "", map[string]string{"go.mod": shopGoMod, "keys.go": keysSource})
	return "keys.go"
}

// subcommands are the commands that take package patterns.
var subcommands = []struct {
	name string
	run  func(args []string, stdout, stderr io.Writer) int
}{
	{name: "check", run: runCheck},
	{name: "ci", run: runCI},
}

func TestRunCheck_and_runCI_refuse_an_argument_that_is_a_flag(t *testing.T) {
	tests := []struct {
		name string
		args []string
		flag string
	}{
		{
			name: "a flag before the patterns is refused",
			args: []string{"-diff=false", "./..."},
			flag: "-diff=false",
		},
		{
			name: "a flag after the patterns is refused",
			args: []string{"./...", "-diff=false"},
			flag: "-diff=false",
		},
		{
			name: "a flag that harms nothing is refused",
			args: []string{"-v", "./..."},
			flag: "-v",
		},
		{
			name: "-h after a pattern is refused",
			args: []string{"./...", "-h"},
			flag: "-h",
		},
	}

	for _, command := range subcommands {
		for _, tt := range tests {
			t.Run(command.name+": "+tt.name, func(t *testing.T) {
				chdirFixableProject(t)
				var stdout, stderr bytes.Buffer

				code := command.run(tt.args, &stdout, &stderr)

				require.NotContains(t, stdout.String(), "== ", "expected %s %q to run no guard", command.name, tt.args)
				require.Equal(t, 2, code, "expected %s %q to exit 2; stderr: %s", command.name, tt.args, stderr.String())
				require.Contains(t, stderr.String(), tt.flag, "expected %s %q to name the argument on stderr", command.name, tt.args)
			})
		}
	}
}

func TestRunCheck_and_runCI_leave_the_files_unchanged_given_diff_false(t *testing.T) {
	for _, command := range subcommands {
		t.Run(command.name, func(t *testing.T) {
			file := chdirFixableProject(t)
			var stdout, stderr bytes.Buffer

			command.run([]string{"-diff=false", "./..."}, &stdout, &stderr)

			got, err := os.ReadFile(file)
			require.NoError(t, err, "expected to read %s", file)
			require.Equal(t, keysSource, string(got), "expected %s -diff=false ./... to leave %s as it was", command.name, file)
		})
	}
}

func TestRunCheck_and_runCI_print_the_usage_for_a_leading_long_help_flag(t *testing.T) {
	tests := []struct {
		name  string
		run   func(args []string, stdout, stderr io.Writer) int
		usage string
	}{
		{
			name:  "check",
			run:   runCheck,
			usage: checkUsage,
		},
		{
			name:  "ci",
			run:   runCI,
			usage: ciUsage,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := tt.run([]string{"--help"}, &stdout, &stderr)

			require.Equal(t, 0, code, "expected %s --help to exit 0; stderr: %s", tt.name, stderr.String())
			require.Equal(t, tt.usage, stdout.String(), "expected %s --help to print its usage", tt.name)
		})
	}
}
