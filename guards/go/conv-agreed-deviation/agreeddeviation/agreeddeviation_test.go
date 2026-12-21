package agreeddeviation_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-agreed-deviation/agreeddeviation"
)

func TestDirectives(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []agreeddeviation.Directive
	}{
		{
			name: "a nolint with a linter list is read with its reason",
			src:  "package p\n\n//nolint:enumstart // zero is unset (agreed enum-zero)\nvar x int\n",
			want: []agreeddeviation.Directive{{Line: 3, Linters: []string{"enumstart"}, Reason: " zero is unset (agreed enum-zero)"}},
		},
		{
			name: "a nolint inside a string literal is not read",
			src:  "package p\n\nvar s = \"//nolint:enumstart\"\n",
			want: nil,
		},
		{
			name: "a nolint with no linter list is not read",
			src:  "package p\n\n//nolint // because\nvar x int\n",
			want: nil,
		},
		{
			name: "several linters are split",
			src:  "package p\n\n//nolint:errcheck,enumstart\nvar x int\n",
			want: []agreeddeviation.Directive{{Line: 3, Linters: []string{"errcheck", "enumstart"}, Reason: ""}},
		},
		{
			name: "a trailing comment after code is read at its line",
			src:  "package p\n\nvar x int //nolint:gosec // why\n",
			want: []agreeddeviation.Directive{{Line: 3, Linters: []string{"gosec"}, Reason: " why"}},
		},
		{
			name: "a space after the colon is read",
			src:  "package p\n\n//nolint: errname // the name is fixed by an API\nvar x int\n",
			want: []agreeddeviation.Directive{{Line: 3, Linters: []string{"errname"}, Reason: " the name is fixed by an API"}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := agreeddeviation.Directives([]byte(tc.src))

			require.Equal(t, tc.want, got, "expected the directives in the source")
		})
	}
}

func TestParseNolint(t *testing.T) {
	tests := []struct {
		name        string
		comment     string
		wantLinters []string
		wantReason  string
		wantOK      bool
	}{
		{name: "a linter list", comment: "//nolint:x", wantLinters: []string{"x"}, wantReason: "", wantOK: true},
		{name: "a space after the colon", comment: "//nolint: x", wantLinters: []string{"x"}, wantReason: "", wantOK: true},
		{name: "a space after the slashes", comment: "// nolint:x", wantLinters: []string{"x"}, wantReason: "", wantOK: true},
		{name: "a name is lowercased", comment: "//nolint:X", wantLinters: []string{"x"}, wantReason: "", wantOK: true},
		{name: "a spaced comma and a reason", comment: "//nolint:errcheck ,x // why", wantLinters: []string{"errcheck", "x"}, wantReason: " why", wantOK: true},
		{name: "two linters", comment: "//nolint:errcheck,x", wantLinters: []string{"errcheck", "x"}, wantReason: "", wantOK: true},
		{name: "a bare nolint", comment: "//nolint", wantLinters: nil, wantReason: "", wantOK: true},
		{name: "a bare nolint with a reason", comment: "//nolint // why", wantLinters: nil, wantReason: "", wantOK: true},
		{name: "a reason glued to the linter list", comment: "//nolint:errcheck// why", wantLinters: []string{"errcheck"}, wantReason: " why", wantOK: true},
		{name: "a tab after nolint is no separator", comment: "//nolint\t// why", wantLinters: nil, wantReason: "", wantOK: false},
		{name: "all is returned as an item", comment: "//nolint:all", wantLinters: []string{"all"}, wantReason: "", wantOK: true},
		{name: "a longer word is no nolint", comment: "//nolintfoo", wantLinters: nil, wantReason: "", wantOK: false},
		{name: "text before nolint is no nolint", comment: "// something nolint:x", wantLinters: nil, wantReason: "", wantOK: false},
		{name: "a block comment is no nolint", comment: "/* nolint:x */", wantLinters: nil, wantReason: "", wantOK: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			linters, reason, ok := agreeddeviation.ParseNolint(tc.comment)

			require.Equal(t, tc.wantOK, ok, "expected ok for %q", tc.comment)
			require.Equal(t, tc.wantLinters, linters, "expected the linters of %q", tc.comment)
			require.Equal(t, tc.wantReason, reason, "expected the reason of %q", tc.comment)
		})
	}
}

func TestCheck(t *testing.T) {
	const noAgreement = "nolint:enumstart deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)"

	tests := []struct {
		name       string
		directives []agreeddeviation.Directive
		agreed     []string
		want       []agreeddeviation.Finding
	}{
		{
			name:       "errcheck alone needs no agreement",
			directives: []agreeddeviation.Directive{{Line: 4, Linters: []string{"errcheck"}, Reason: " // best effort"}},
			agreed:     nil,
			want:       nil,
		},
		{
			name:       "errcheck beside another linter needs agreement",
			directives: []agreeddeviation.Directive{{Line: 4, Linters: []string{"enumstart", "errcheck"}, Reason: " // no name"}},
			agreed:     nil,
			want:       []agreeddeviation.Finding{{Line: 4, Msg: "nolint:enumstart,errcheck deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)"}},
		},
		{
			name:       "a spaced colon with no agreed name is a finding",
			directives: []agreeddeviation.Directive{{Line: 4, Linters: []string{"errname"}, Reason: " why"}},
			agreed:     nil,
			want:       []agreeddeviation.Finding{{Line: 4, Msg: "nolint:errname deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)"}},
		},
		{
			name:       "errcheck beside a spaced-out linter is a finding",
			directives: []agreeddeviation.Directive{{Line: 4, Linters: []string{"errcheck", "errname"}, Reason: ""}},
			agreed:     nil,
			want:       []agreeddeviation.Finding{{Line: 4, Msg: "nolint:errcheck,errname deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)"}},
		},
		{
			name:       "errcheck listed twice needs no agreement",
			directives: []agreeddeviation.Directive{{Line: 4, Linters: []string{"errcheck", "errcheck"}, Reason: ""}},
			agreed:     nil,
			want:       nil,
		},
		{
			name:       "a lowercased linter is named in the finding",
			directives: []agreeddeviation.Directive{{Line: 4, Linters: []string{"x"}, Reason: ""}},
			agreed:     nil,
			want:       []agreeddeviation.Finding{{Line: 4, Msg: "nolint:x deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)"}},
		},
		{
			name:       "an agreed name the record holds passes",
			directives: []agreeddeviation.Directive{{Line: 4, Linters: []string{"enumstart"}, Reason: " // unset (agreed enum-zero)"}},
			agreed:     []string{"enum-zero"},
			want:       nil,
		},
		{
			name:       "the first agreed name counts",
			directives: []agreeddeviation.Directive{{Line: 4, Linters: []string{"enumstart"}, Reason: " // (agreed enum-zero) and (agreed other)"}},
			agreed:     []string{"enum-zero"},
			want:       nil,
		},
		{
			name:       "a reason with no agreed name is a finding",
			directives: []agreeddeviation.Directive{{Line: 7, Linters: []string{"enumstart"}, Reason: " // zero is unset"}},
			agreed:     []string{"enum-zero"},
			want:       []agreeddeviation.Finding{{Line: 7, Msg: noAgreement}},
		},
		{
			name:       "a name the record lacks is a finding",
			directives: []agreeddeviation.Directive{{Line: 7, Linters: []string{"enumstart"}, Reason: " // (agreed enum-other)"}},
			agreed:     []string{"enum-zero"},
			want:       []agreeddeviation.Finding{{Line: 7, Msg: "nolint:enumstart names agreement enum-other, which .bjornstack/conventions.md has no \"- deviation: enum-other\" entry for (c-pbp-review)"}},
		},
		{
			name:       "an uppercase name is no agreement",
			directives: []agreeddeviation.Directive{{Line: 7, Linters: []string{"enumstart"}, Reason: " // (agreed Enum-Zero)"}},
			agreed:     []string{"Enum-Zero"},
			want:       []agreeddeviation.Finding{{Line: 7, Msg: noAgreement}},
		},
		{
			name:       "an underscore in a name is no agreement",
			directives: []agreeddeviation.Directive{{Line: 7, Linters: []string{"enumstart"}, Reason: " // (agreed enum_zero)"}},
			agreed:     []string{"enum_zero"},
			want:       []agreeddeviation.Finding{{Line: 7, Msg: noAgreement}},
		},
		{
			name:       "a name with a trailing hyphen is no agreement",
			directives: []agreeddeviation.Directive{{Line: 7, Linters: []string{"enumstart"}, Reason: " // (agreed enum-)"}},
			agreed:     []string{"enum-"},
			want:       []agreeddeviation.Finding{{Line: 7, Msg: noAgreement}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := agreeddeviation.Check(tc.directives, tc.agreed)

			require.Equal(t, tc.want, got, "expected the findings for the directives")
		})
	}
}

// write creates a file under dir with the content.
func write(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755), "expected to create the directory")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644), "expected to write the file")
}

const unagreed = "package p\n\n//nolint:enumstart // no name\nvar x int\n"

func TestCheckDir(t *testing.T) {
	for _, skipped := range []string{".hidden", "vendor", "node_modules"} {
		t.Run("skips "+skipped, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, filepath.Join(skipped, "a.go"), unagreed)

			got, err := agreeddeviation.CheckDir(dir, nil)

			require.NoError(t, err, "expected the walk to succeed")
			require.Empty(t, got, "expected files under "+skipped+" to be skipped")
		})
	}

	t.Run("a path is the dir joined with the file's path", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, filepath.Join("sub", "a.go"), unagreed)
		write(t, dir, "notes.txt", "//nolint:enumstart\n")

		got, err := agreeddeviation.CheckDir(dir, nil)

		require.NoError(t, err, "expected the walk to succeed")
		require.Equal(t, []agreeddeviation.PathFinding{{
			Path: filepath.Join(dir, "sub", "a.go"),
			Finding: agreeddeviation.Finding{
				Line: 3,
				Msg:  "nolint:enumstart deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)",
			},
		}}, got, "expected one finding in the Go file only")
	})

	t.Run("a file that cannot be read is an error", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, "a.go", unagreed)
		require.NoError(t, os.Chmod(filepath.Join(dir, "a.go"), 0), "expected to remove read permission")

		_, err := agreeddeviation.CheckDir(dir, nil)

		require.Error(t, err, "expected an unreadable file to fail the check")
	})
}

func TestPathFinding_String(t *testing.T) {
	got := agreeddeviation.PathFinding{Path: "a/b.go", Finding: agreeddeviation.Finding{Line: 3, Msg: "msg"}}.String()

	require.Equal(t, "a/b.go:3: msg", got, "expected path, line and message")
}
