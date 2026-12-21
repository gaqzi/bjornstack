package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	agreedEntry = "- deviation: enum-zero-unset\n" +
		"  packages: .\n" +
		"  why: zero is the unset state\n" +
		"  trigger: a second unset sentinel appears\n" +
		"  review-by: 2099-01-01\n"

	noAgreementMsg = "nolint:enumstart deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)"
	otherAgreement = "nolint:enumstart names agreement enum-other, which .bjornstack/conventions.md has no \"- deviation: enum-other\" entry for (c-pbp-review)"
)

// writeFiles writes each path under dir with its content.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	for path, content := range files {
		full := filepath.Join(dir, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755), "expected to make the directory of %s", path)
		require.NoError(t, os.WriteFile(full, []byte(content), 0o644), "expected to write %s", path)
	}
}

// goFile is a Go file with one nolint comment on its second line.
func goFile(nolint string) string {
	return "package tiny\n" + nolint + "\nvar X int\n"
}

func runIn(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()

	var out, errOut bytes.Buffer
	code = runAgreedDeviation(args, &out, &errOut)

	return code, out.String(), errOut.String()
}

func TestRunAgreedDeviation_Findings(t *testing.T) {
	tests := []struct {
		name       string
		files      map[string]string
		wantCode   int
		wantStdout string
	}{
		{
			name: "a nolint with its agreement in the record passes",
			files: map[string]string{
				"tiny.go":                    goFile("//nolint:enumstart // zero is the unset state (agreed enum-zero-unset)"),
				".bjornstack/conventions.md": agreedEntry,
			},
			wantCode:   0,
			wantStdout: "",
		},
		{
			name: "a nolint with no agreement in its reason is reported at its line",
			files: map[string]string{
				"tiny.go":                    goFile("//nolint:enumstart // zero is the unset state"),
				".bjornstack/conventions.md": agreedEntry,
			},
			wantCode:   1,
			wantStdout: "tiny.go:2: " + noAgreementMsg + "\n",
		},
		{
			name: "an agreement the record lacks is reported",
			files: map[string]string{
				"tiny.go":                    goFile("//nolint:enumstart // zero is the unset state (agreed enum-other)"),
				".bjornstack/conventions.md": agreedEntry,
			},
			wantCode:   1,
			wantStdout: "tiny.go:2: " + otherAgreement + "\n",
		},
		{
			name: "a missing record counts as no entry, so an agreed name is reported",
			files: map[string]string{
				"tiny.go": goFile("//nolint:enumstart // zero is the unset state (agreed enum-other)"),
			},
			wantCode:   1,
			wantStdout: "tiny.go:2: " + otherAgreement + "\n",
		},
		{
			name: "a nolint naming only errcheck needs no agreement",
			files: map[string]string{
				"tiny.go": goFile("//nolint:errcheck // best-effort close"),
			},
			wantCode:   0,
			wantStdout: "",
		},
		{
			name: "a nolint naming errcheck beside another linter needs an agreement",
			files: map[string]string{
				"tiny.go": goFile("//nolint:enumstart,errcheck // zero is the unset state"),
			},
			wantCode:   1,
			wantStdout: "tiny.go:2: nolint:enumstart,errcheck deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)\n",
		},
		{
			name: "a nolint with no linter list is left to nolint-reason",
			files: map[string]string{
				"tiny.go": goFile("//nolint // because"),
			},
			wantCode:   0,
			wantStdout: "",
		},
		{
			name: "a name that is not lowercase words joined by hyphens is not an agreement",
			files: map[string]string{
				"tiny.go":                    goFile("//nolint:enumstart // zero is the unset state (agreed Enum_Zero)"),
				".bjornstack/conventions.md": agreedEntry,
			},
			wantCode:   1,
			wantStdout: "tiny.go:2: " + noAgreementMsg + "\n",
		},
		{
			name: "a finding in a subdirectory names its path under the directory",
			files: map[string]string{
				"pkg/inner/tiny.go": goFile("//nolint:enumstart // zero is the unset state"),
			},
			wantCode:   1,
			wantStdout: "pkg/inner/tiny.go:2: " + noAgreementMsg + "\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFiles(t, dir, tt.files)
			t.Chdir(dir)

			code, stdout, stderr := runIn(t)

			require.Equal(t, tt.wantCode, code, "expected the exit code of runAgreedDeviation with stderr %q", stderr)
			require.Equal(t, tt.wantStdout, stdout, "expected the findings on stdout")
		})
	}
}

func TestRunAgreedDeviation_ExplicitDir(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"tiny.go": goFile("//nolint:enumstart // zero is the unset state"),
	})

	code, stdout, _ := runIn(t, dir)

	require.Equal(t, 1, code, "expected exit 1 for a finding under the named directory")
	require.Equal(t, filepath.Join(dir, "tiny.go")+":2: "+noAgreementMsg+"\n", stdout, "expected the path to be the directory joined with the file")
}

func TestRunAgreedDeviation_UnreadableRecord(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"tiny.go": "package tiny\n"})
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".bjornstack", "conventions.md"), 0o755), "expected to make the record a directory")

	code, stdout, stderr := runIn(t, dir)

	require.Equal(t, 2, code, "expected exit 2 for a record that cannot be read")
	require.Empty(t, stdout, "expected no findings on stdout")
	require.Contains(t, stderr, "conventions.md", "expected stderr to name the record")
}

func TestRunAgreedDeviation_UnknownDirectory(t *testing.T) {
	code, stdout, stderr := runIn(t, filepath.Join(t.TempDir(), "absent"))

	require.Equal(t, 2, code, "expected exit 2 for a directory that does not exist")
	require.Empty(t, stdout, "expected no findings on stdout")
	require.NotEmpty(t, stderr, "expected the error on stderr")
}
