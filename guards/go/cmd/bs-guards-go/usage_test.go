package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type usageRun struct {
	code   int
	done   bool
	stdout string
	stderr string
}

func runUsageWith(args ...string) usageRun {
	var stdout, stderr strings.Builder
	code, done := runUsage(args, &stdout, &stderr)
	return usageRun{code: code, done: done, stdout: stdout.String(), stderr: stderr.String()}
}

func TestRunUsage(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want usageRun
	}{
		{
			name: "-help prints the usage on stdout and exits 0",
			args: []string{"-help"},
			want: usageRun{code: 0, done: true, stdout: usage, stderr: ""},
		},
		{
			name: "--help prints the same usage on stdout and exits 0",
			args: []string{"--help"},
			want: usageRun{code: 0, done: true, stdout: usage, stderr: ""},
		},
		{
			name: "-h prints the same usage on stdout and exits 0",
			args: []string{"-h"},
			want: usageRun{code: 0, done: true, stdout: usage, stderr: ""},
		},
		{
			name: "no arguments print the usage on stderr and exit 1",
			args: []string{},
			want: usageRun{code: 1, done: true, stdout: "", stderr: usage},
		},
		{
			name: "help alone prints the usage and leaves the rest to the multichecker",
			args: []string{"help"},
			want: usageRun{code: 0, done: false, stdout: usage, stderr: ""},
		},
		{
			name: "help for one analyzer prints nothing and is left to the multichecker",
			args: []string{"help", "testnames"},
			want: usageRun{code: 0, done: false, stdout: "", stderr: ""},
		},
		{
			name: "go vet's -flags query prints nothing and is left to the multichecker",
			args: []string{"-flags"},
			want: usageRun{code: 0, done: false, stdout: "", stderr: ""},
		},
		{
			name: "go vet's version query prints nothing and is left to the multichecker",
			args: []string{"-V=full"},
			want: usageRun{code: 0, done: false, stdout: "", stderr: ""},
		},
		{
			name: "go vet's .cfg file prints nothing and is left to the multichecker",
			args: []string{"x.cfg"},
			want: usageRun{code: 0, done: false, stdout: "", stderr: ""},
		},
		{
			name: "a package pattern prints nothing and is left to the multichecker",
			args: []string{"./..."},
			want: usageRun{code: 0, done: false, stdout: "", stderr: ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runUsageWith(tt.args...)

			require.Equal(t, tt.want, got, "expected this result of runUsage(%q)", tt.args)
		})
	}
}

func TestRunUsage_usage_text(t *testing.T) {
	// A command's line starts with its name, alone or after the binary's,
	// and goes on with at least two words saying what it does.
	tests := []struct {
		name    string
		pattern string
	}{
		{
			name:    "check is said to run every guard that does not run the tests again",
			pattern: `(?m)^  check             run every guard that does not run the tests again$`,
		},
		{
			name:    "ci is said to run what check runs and the two slow guards",
			pattern: `(?m)^  ci                run what check runs, then tz-matrix and shuffle$`,
		},
		{
			name:    "agreed-deviation has a line saying what it does",
			pattern: `(?m)^[ \t]*(bs-guards-go )?agreed-deviation([ \t]+[^ \t\n]+){2,}`,
		},
		{
			name:    "-version has a line saying what it does",
			pattern: `(?m)^[ \t]*(bs-guards-go )?-version([ \t]+[^ \t\n]+){2,}`,
		},
		{
			name:    "a command's -h is said to tell more",
			pattern: `<command> -h`,
		},
		{
			name:    "the invocation with flags and packages is said to run the analyzers",
			pattern: `bs-guards-go \[-flag\] \[package\]"?[^\n]*analyzers`,
		},
		{
			name:    "the help command is said to list the analyzers",
			pattern: `bs-guards-go help"?[^\n]*list`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := runUsageWith("-help")

			require.Regexp(t, tt.pattern, got.stdout, "expected the usage of runUsage(-help) to say this")
		})
	}
}
