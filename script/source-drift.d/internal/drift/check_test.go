package drift_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/script/source-drift/internal/drift"
	"github.com/gaqzi/bjornstack/script/source-drift/internal/gomd"
)

const (
	uberRepo = "github.com/uber-go/guide"
	uberPin  = "1d60a91aa5e8"
	// enumDoc is style.md at the pin; "Start Enums at One" is lines 2-3.
	enumDoc   = "# Guide\n## Start Enums at One\ntext\n## Next\n"
	enumStart = "enum-start: github.com/uber-go/guide style.md 1d60a91aa5e8 "

	line3  = "@@ -3 +3 @@\n-text\n+more"
	line9  = "@@ -8,3 +8,3 @@\n \n-Start enums at one.\n+Start enums at 1.\n "
	after9 = "@@ -9,2 +9,3 @@\n Start enums at one.\n+More.\n "
	after3 = "@@ -3,2 +3,3 @@\n text\n+More.\n ## Next"
)

type (
	changeFunc func(t *testing.T, path string) (drift.Change, bool, error)
	fileFunc   func(t *testing.T, path string) (string, error)
)

// comparisonStub answers with change and file; a call to one left nil fails the
// test.
type comparisonStub struct {
	t      *testing.T
	change changeFunc
	file   fileFunc
}

func (c comparisonStub) Change(_ context.Context, path string) (drift.Change, bool, error) {
	c.t.Helper()
	if c.change == nil {
		c.t.Errorf("unexpected Change call for %s", path)
		return drift.Change{}, false, errors.New("unexpected Change call")
	}
	return c.change(c.t, path)
}

func (c comparisonStub) File(_ context.Context, path string) (string, error) {
	c.t.Helper()
	if c.file == nil {
		c.t.Errorf("unexpected File call for %s", path)
		return "", errors.New("unexpected File call")
	}
	return c.file(c.t, path)
}

// changing answers Change for style.md.
func changing(change drift.Change, changed bool, err error) changeFunc {
	return func(t *testing.T, path string) (drift.Change, bool, error) {
		t.Helper()
		assertStylePath(t, "Change", path)
		return change, changed, err
	}
}

func patched(patch string) changeFunc {
	return changing(drift.Change{Gone: false, Patch: patch}, true, nil)
}

// holding answers File for style.md.
func holding(doc string, err error) fileFunc {
	return func(t *testing.T, path string) (string, error) {
		t.Helper()
		assertStylePath(t, "File", path)
		return doc, err
	}
}

func assertStylePath(t *testing.T, call, path string) {
	t.Helper()
	assert.Equal(t, "style.md", path, "expected %s to ask for style.md", call)
}

// comparing answers for uber-go/guide at its pin with the comparison or err.
func comparing(t *testing.T, comparison drift.Comparison, err error) drift.Compare {
	t.Helper()
	return func(_ context.Context, repo, pin string) (drift.Comparison, error) {
		assert.Equal(t, uberRepo, repo, "expected Compare of uber-go/guide")
		assert.Equal(t, uberPin, pin, "expected Compare at uber-go/guide's pin")
		return comparison, err
	}
}

func styleCite(start, end int, heading string) gomd.Cite {
	return gomd.Cite{Key: "U", Path: "style.md", Start: start, End: end, Heading: heading}
}

func enumCitation(start, end int, heading string) drift.Citation {
	return drift.Citation{
		Rule: gomd.Rule{ID: "enum-start", Source: "U", Differs: false},
		Row:  gomd.Row{KeyCell: "U", PinCell: "", Repo: uberRepo, Pin: uberPin},
		Cite: styleCite(start, end, heading),
	}
}

func TestChecker_Check(t *testing.T) {
	cases := []struct {
		name     string
		citation drift.Citation
		change   changeFunc
		file     fileFunc
		want     []string
	}{
		{
			name:     "a changed line range is reported with its lines",
			citation: enumCitation(7, 9, ""),
			change:   patched(line9),
			file:     nil,
			want:     []string{enumStart + "lines 7-9"},
		},
		{
			name:     "a single line cite names its line",
			citation: enumCitation(9, 9, ""),
			change:   patched(line9),
			file:     nil,
			want:     []string{enumStart + "line 9"},
		},
		{
			name:     "a changed file under a bare cite is reported as the whole file",
			citation: enumCitation(0, 0, ""),
			change:   patched(line9),
			file:     nil,
			want:     []string{enumStart + "whole file"},
		},
		{
			name:     "a changed heading section is reported with its heading",
			citation: enumCitation(0, 0, "Start Enums at One"),
			change:   patched(line3),
			file:     holding(enumDoc, nil),
			want:     []string{enumStart + `"Start Enums at One"`},
		},
		{
			name:     "a file that is gone is flagged without reading it",
			citation: enumCitation(0, 0, "Start Enums at One"),
			change:   changing(drift.Change{Gone: true, Patch: ""}, true, nil),
			file:     nil,
			want:     []string{enumStart + `"Start Enums at One"`},
		},
		{
			name:     "an unchanged file is neither read nor flagged",
			citation: enumCitation(0, 0, "Start Enums at One"),
			change:   changing(drift.Change{}, false, nil),
			file:     nil,
			want:     nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			comparison := comparisonStub{t: t, change: tc.change, file: tc.file}
			checker := drift.NewChecker(comparing(t, comparison, nil))

			got, failures := checker.Check(t.Context(), []drift.Citation{tc.citation})

			require.Equal(t, tc.want, got, "expected Check to flag these sources")
			require.Nil(t, failures, "expected Check to report no failure")
		})
	}
}

func TestChecker_Check_a_source_that_cannot_be_checked_is_a_failure(t *testing.T) {
	cases := []struct {
		name       string
		citation   drift.Citation
		compareErr error
		change     changeFunc
		file       fileFunc
		wantReason string
	}{
		{
			name:       "the comparison fails",
			citation:   enumCitation(0, 0, ""),
			compareErr: errors.New("boom"),
			change:     nil,
			file:       nil,
			wantReason: "boom",
		},
		{
			name:       "the change cannot be read",
			citation:   enumCitation(0, 0, ""),
			compareErr: nil,
			change:     changing(drift.Change{}, false, errors.New("boom")),
			file:       nil,
			wantReason: "boom",
		},
		{
			name:       "the file at the pin cannot be read",
			citation:   enumCitation(0, 0, "Start Enums at One"),
			compareErr: nil,
			change:     patched(line3),
			file:       holding("", errors.New("boom")),
			wantReason: "boom",
		},
		{
			name:       "the change cannot be placed in the cited lines",
			citation:   enumCitation(7, 9, ""),
			compareErr: nil,
			change:     patched(""),
			file:       nil,
			wantReason: "no patch",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			comparison := comparisonStub{t: t, change: tc.change, file: tc.file}
			checker := drift.NewChecker(comparing(t, comparison, tc.compareErr))

			flagged, failures := checker.Check(t.Context(), []drift.Citation{tc.citation})

			want := []string{"github.com/uber-go/guide style.md 1d60a91aa5e8 (U)"}
			require.Nil(t, flagged, "expected Check to flag nothing")
			require.Equal(t, want, failedSources(failures), "expected Check to fail this source")
			assertReason(t, failures, tc.wantReason)
		})
	}
}

func TestChecker_Check_a_group_that_fails_is_reported_once(t *testing.T) {
	checker := drift.NewChecker(comparing(t, nil, errors.New("boom")))

	flagged, failures := checker.Check(t.Context(), []drift.Citation{enumCitation(7, 9, ""), enumCitation(9, 9, "")})

	want := []string{"github.com/uber-go/guide style.md 1d60a91aa5e8 (U)"}
	require.Nil(t, flagged, "expected Check to flag nothing")
	require.Equal(t, want, failedSources(failures), "expected Check to report the failed group once")
}

// failedSources cuts each failure after its source and group, leaving out the
// reason.
func failedSources(failures []error) []string {
	var got []string
	for _, failure := range failures {
		source, _, ok := strings.Cut(failure.Error(), "): ")
		if ok {
			source += ")"
		}
		got = append(got, source)
	}
	return got
}

func assertReason(t *testing.T, failures []error, reason string) {
	t.Helper()
	for _, failure := range failures {
		require.ErrorContains(t, failure, reason, "expected each failure of Check to give its reason")
	}
}

func TestSectionChanged(t *testing.T) {
	cases := []struct {
		name   string
		change drift.Change
		doc    string
		cite   gomd.Cite
		want   bool
	}{
		{
			name:   "a line range a changed line overlaps is changed",
			change: drift.Change{Gone: false, Patch: line9},
			doc:    "",
			cite:   styleCite(7, 9, ""),
			want:   true,
		},
		{
			name:   "a line range ignores lines added after it",
			change: drift.Change{Gone: false, Patch: after9},
			doc:    "",
			cite:   styleCite(7, 9, ""),
			want:   false,
		},
		{
			name:   "a heading takes in lines added before the next heading",
			change: drift.Change{Gone: false, Patch: after3},
			doc:    enumDoc,
			cite:   styleCite(0, 0, "Start Enums at One"),
			want:   true,
		},
		{
			name:   "a heading ignores a change outside its section",
			change: drift.Change{Gone: false, Patch: line9},
			doc:    enumDoc,
			cite:   styleCite(0, 0, "Start Enums at One"),
			want:   false,
		},
		{
			name:   "a whole file is changed even with no patch",
			change: drift.Change{Gone: false, Patch: ""},
			doc:    "",
			cite:   styleCite(0, 0, ""),
			want:   true,
		},
		{
			name:   "a file that is gone changes a line range",
			change: drift.Change{Gone: true, Patch: ""},
			doc:    "",
			cite:   styleCite(7, 9, ""),
			want:   true,
		},
		{
			name:   "a file that is gone changes a heading with no file to read",
			change: drift.Change{Gone: true, Patch: ""},
			doc:    "",
			cite:   styleCite(0, 0, "Start Enums at One"),
			want:   true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := drift.SectionChanged(tc.change, tc.doc, tc.cite)

			require.NoError(t, err, "expected SectionChanged to decide the cite")
			require.Equal(t, tc.want, got, "expected SectionChanged's answer")
		})
	}
}

func TestSectionChanged_a_cite_that_cannot_be_decided_is_an_error(t *testing.T) {
	cases := []struct {
		name   string
		change drift.Change
		doc    string
		cite   gomd.Cite
		want   string
	}{
		{
			name:   "no patch under a line range",
			change: drift.Change{Gone: false, Patch: ""},
			doc:    "",
			cite:   styleCite(7, 9, ""),
			want:   "no patch to find lines 7-9 in",
		},
		{
			name:   "no patch under a heading",
			change: drift.Change{Gone: false, Patch: ""},
			doc:    enumDoc,
			cite:   styleCite(0, 0, "Start Enums at One"),
			want:   `no patch to find heading "Start Enums at One" in`,
		},
		{
			name:   "a heading the pinned file does not have",
			change: drift.Change{Gone: false, Patch: line9},
			doc:    enumDoc,
			cite:   styleCite(0, 0, "Nil Slices"),
			want:   `heading "Nil Slices" not found at the pin`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed, err := drift.SectionChanged(tc.change, tc.doc, tc.cite)

			require.ErrorContains(t, err, tc.want, "expected SectionChanged to say why it cannot decide")
			require.False(t, changed, "expected SectionChanged to answer unchanged beside its error")
		})
	}
}
