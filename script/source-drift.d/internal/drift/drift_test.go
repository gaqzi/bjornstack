package drift_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/script/source-drift/internal/drift"
)

const (
	twoHunks  = "@@ -1,2 +1,4 @@\n a\n+x\n+y\n b\n@@ -20,3 +22,3 @@\n c\n-d\n+e\n f"
	gitDiff   = "diff --git a/style.md b/style.md\nindex 111..222 100644\n--- a/style.md\n+++ b/style.md\n@@ -10 +10 @@\n-a\n+b\n"
	dashes    = "@@ -4,3 +4,2 @@\n a\n--- a comment\n b"
	noNewline = "@@ -1,2 +1,2 @@\n a\n-b\n\\ No newline at end of file\n+c\n\\ No newline at end of file"
	inserted  = "@@ -5,0 +6,2 @@\n+x\n+y"
	removed   = "@@ -3,2 +2,0 @@\n-x\n-y"
	amid      = "@@ -10,7 +10,6 @@\n a\n b\n c\n-d\n e\n f\n g"
)

func TestEdits_Touches(t *testing.T) {
	cases := []struct {
		name        string
		patch       string
		start, end  int
		wantLines   bool
		wantSection bool
	}{
		{name: "a later hunk is numbered by the old file", patch: twoHunks, start: 21, end: 21, wantLines: true, wantSection: true},
		{name: "a git diff counts its hunk", patch: gitDiff, start: 10, end: 10, wantLines: true, wantSection: true},
		{name: "a git diff's file headers are no changes", patch: gitDiff, start: 1, end: 9, wantLines: false, wantSection: false},
		{name: "a removed line starting with dashes is a removal", patch: dashes, start: 5, end: 5, wantLines: true, wantSection: true},
		{name: "a missing-newline marker takes no line number", patch: noNewline, start: 3, end: 3, wantLines: false, wantSection: false},
		{name: "an insertion without context falls after its old line", patch: inserted, start: 5, end: 6, wantLines: true, wantSection: true},
		{name: "lines added after the last line count only for a section", patch: inserted, start: 1, end: 5, wantLines: false, wantSection: true},
		{name: "lines added before the first line do not count", patch: inserted, start: 6, end: 9, wantLines: false, wantSection: false},
		{name: "a removal without context starts at its old line", patch: removed, start: 4, end: 4, wantLines: true, wantSection: true},
		{name: "a removal's leading context does not count", patch: amid, start: 10, end: 12, wantLines: false, wantSection: false},
		{name: "a removal's trailing context does not count", patch: amid, start: 14, end: 16, wantLines: false, wantSection: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			edits := drift.ParsePatch(tc.patch)

			lines, section := edits.Touches(tc.start, tc.end), edits.TouchesSection(tc.start, tc.end)

			require.Equal(t, tc.wantLines, lines, "expected Touches(%d, %d)'s answer", tc.start, tc.end)
			require.Equal(t, tc.wantSection, section, "expected TouchesSection(%d, %d)'s answer", tc.start, tc.end)
		})
	}
}

func FuzzParsePatch(f *testing.F) {
	for _, patch := range []string{twoHunks, gitDiff, dashes, noNewline, inserted, removed, "@@ -", ""} {
		f.Add(patch, 1, 5)
	}
	f.Fuzz(func(t *testing.T, patch string, start, end int) {
		edits := drift.ParsePatch(patch)

		lines, section := edits.Touches(start, end), edits.TouchesSection(start, end)

		assertSectionTakesInLines(t, lines, section)
	})
}

func assertSectionTakesInLines(t *testing.T, lines, section bool) {
	t.Helper()
	require.False(t, lines && !section, "expected TouchesSection to hold whenever Touches does")
}

func TestSection(t *testing.T) {
	doc := func(lines ...string) string { return strings.Join(lines, "\n") + "\n" }
	cases := []struct {
		name      string
		doc       string
		cited     string
		wantStart int
		wantEnd   int
		wantOK    bool
	}{
		{
			name:      "a heading of a higher level ends the section",
			doc:       doc("# Top", "### Wanted", "#hashtag", "# Next"),
			cited:     "Wanted",
			wantStart: 2, wantEnd: 3, wantOK: true,
		},
		{
			name:      "the last section ends at the last line",
			doc:       doc("## Wanted", "text", "more"),
			cited:     "Wanted",
			wantStart: 1, wantEnd: 3, wantOK: true,
		},
		{
			name:      "indented and tilde fences hold no headings",
			doc:       doc("## Wanted", "  ```sh", "## no", "  ```", "~~~", "```", "## no", "~~~", "## Next"),
			cited:     "Wanted",
			wantStart: 1, wantEnd: 8, wantOK: true,
		},
		{
			name:      "the heading quoted in a longer fence is passed over",
			doc:       doc("````md", "```", "## Wanted", "```", "````", "## Wanted"),
			cited:     "Wanted",
			wantStart: 6, wantEnd: 6, wantOK: true,
		},
		{
			name:      "a heading only inside a fence is not found",
			doc:       doc("```", "## Wanted", "```"),
			cited:     "Wanted",
			wantStart: 0, wantEnd: 0, wantOK: false,
		},
		{
			name:      "code backticks in the heading need not be cited",
			doc:       doc("### Don't call `t.Fatal` from separate goroutines"),
			cited:     "Don't call t.Fatal from separate goroutines",
			wantStart: 1, wantEnd: 1, wantOK: true,
		},
		{
			name:      "code backticks in the cite need not be in the heading",
			doc:       doc(`### Use "time" to handle time`),
			cited:     "Use `\"time\"` to handle time",
			wantStart: 1, wantEnd: 1, wantOK: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start, end, ok := drift.Section(tc.doc, tc.cited)

			require.Equal(t, tc.wantStart, start, "expected Section's first line")
			require.Equal(t, tc.wantEnd, end, "expected Section's last line")
			require.Equal(t, tc.wantOK, ok, "expected Section's found answer")
		})
	}
}
