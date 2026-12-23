package record_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-conventions-record/record"
)

// today is the day every case checks on, after the default entry's
// review-by date of 2027-06-01 only when a case moves it.
var today = time.Date(2027, 3, 1, 0, 0, 0, 0, time.UTC)

// entry returns a valid old-form entry as lines, with lines replaced or
// added by the options.
func entry(options ...func(map[string]string)) string {
	fields := map[string]string{
		"head":      "- old-form: encoding/json v1",
		"packages":  "  packages: internal/billing",
		"why":       "  why: v2 changes wire output",
		"trigger":   "  trigger: a full pass over the billing API",
		"review-by": "  review-by: 2027-06-01",
		"extra":     "",
	}
	for _, opt := range options {
		opt(fields)
	}
	var lines []string
	for _, key := range []string{"head", "packages", "why", "trigger", "review-by", "extra"} {
		if fields[key] != "" {
			lines = append(lines, fields[key])
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func with(key, line string) func(map[string]string) {
	return func(f map[string]string) { f[key] = line }
}

func without(key string) func(map[string]string) {
	return with(key, "")
}

func TestCheck_AValidEntryHasNoProblems(t *testing.T) {
	got := record.Check("# Conventions\n\nProse is left alone.\n\n"+entry(), today)

	require.Empty(t, got, "expected a valid record to pass")
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []record.Problem
	}{
		{
			name: "an entry past its review-by date is overdue",
			text: entry(with("review-by", "  review-by: 2027-02-28")),
			want: []record.Problem{{5, `old-form "encoding/json v1" was due for review on 2027-02-28; review it, then move the date or migrate and remove the entry`}},
		},
		{
			name: "an entry due today is not yet overdue",
			text: entry(with("review-by", "  review-by: 2027-03-01")),
			want: nil,
		},
		{
			name: "a missing field is reported at the entry's first line",
			text: entry(without("trigger")),
			want: []record.Problem{{1, "old-form entry has no trigger field"}},
		},
		{
			name: "a missing review-by is reported and nothing is overdue",
			text: entry(without("review-by")),
			want: []record.Problem{{1, "old-form entry has no review-by field"}},
		},
		{
			name: "an empty field is reported at its line",
			text: entry(with("why", "  why:")),
			want: []record.Problem{{3, "field why is empty"}},
		},
		{
			name: "a review-by that is not a date is reported",
			text: entry(with("review-by", "  review-by: next quarter")),
			want: []record.Problem{{5, `review-by "next quarter" is not a date (YYYY-MM-DD)`}},
		},
		{
			name: "an unknown field is reported",
			text: entry(with("extra", "  owner: billing team")),
			want: []record.Problem{{6, `unknown field "owner"; the fields are packages, why, trigger, review-by`}},
		},
		{
			name: "a field given twice is reported",
			text: entry(with("extra", "  why: again")),
			want: []record.Problem{{6, `field "why" given twice`}},
		},
		{
			name: "a line in an entry that is not a field is reported",
			text: entry(with("extra", "  this is prose")),
			want: []record.Problem{{6, `line in an entry is not "<field>: <value>"`}},
		},
		{
			name: "an exception entry takes the same fields",
			text: entry(with("head", "- exception: layout-cmd")),
			want: nil,
		},
		{
			name: "a deviation entry takes the same fields",
			text: entry(with("head", "- deviation: enum-zero-unset")),
			want: nil,
		},
		{
			name: "a list item of another kind is reported",
			text: "- layout-cmd: main stays at the root\n",
			want: []record.Problem{{1, `entry does not start with "- old-form: <subject>", "- exception: <subject>" or "- deviation: <subject>"`}},
		},
		{
			name: "an entry with no subject is reported",
			text: entry(with("head", "- old-form:")),
			want: []record.Problem{{1, "old-form entry names no subject"}},
		},
		{
			name: "a blank line ends an entry, so a field after it is not part of one",
			text: entry(without("review-by")) + "\n  review-by: 2027-06-01\n",
			want: []record.Problem{{1, "old-form entry has no review-by field"}},
		},
		{
			name: "an entry's problems come before those of a later line that starts no entry",
			text: "- old-form: x\n- bogus\n",
			want: []record.Problem{
				{1, "old-form entry has no packages field"},
				{1, "old-form entry has no why field"},
				{1, "old-form entry has no trigger field"},
				{1, "old-form entry has no review-by field"},
				{2, `entry does not start with "- old-form: <subject>", "- exception: <subject>" or "- deviation: <subject>"`},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := record.Check(tc.text, today)

			require.Equal(t, tc.want, got, "expected the problems to match")
		})
	}
}

func TestSubjects(t *testing.T) {
	tests := []struct {
		name string
		text string
		kind string
		want []string
	}{
		{
			name: "only the kind asked for is returned, in order",
			text: "- deviation: a-one\n- old-form: other\n- deviation: b-two\n",
			kind: "deviation",
			want: []string{"a-one", "b-two"},
		},
		{
			name: "a subject is trimmed",
			text: "- deviation:   spaced-out  \n",
			kind: "deviation",
			want: []string{"spaced-out"},
		},
		{
			name: "indented field lines and prose are ignored",
			text: "# Conventions\n\nprose\n- deviation: real\n  deviation: indented\n  - deviation: nested\n",
			kind: "deviation",
			want: []string{"real"},
		},
		{
			name: "a kind with no entry returns nothing",
			text: "- old-form: x\n",
			kind: "deviation",
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := record.Subjects(tc.text, tc.kind)

			require.Equal(t, tc.want, got, "expected the subjects of the kind")
		})
	}
}

func TestPackages(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []record.Field
	}{
		{
			name: "each matching entry gives its field and line, in order",
			text: entry() + "\n" + entry(with("packages", "  packages: internal/board")),
			want: []record.Field{{Line: 2, Value: "internal/billing"}, {Line: 8, Value: "internal/board"}},
		},
		{
			name: "an entry of another kind gives none",
			text: entry(with("head", "- exception: encoding/json v1")),
			want: nil,
		},
		{
			name: "an entry for another subject gives none",
			text: entry(with("head", "- old-form: github.com/google/uuid")),
			want: nil,
		},
		{
			name: "trailing spaces after the subject are ignored",
			text: entry(with("head", "- old-form: encoding/json v1  ")),
			want: []record.Field{{Line: 2, Value: "internal/billing"}},
		},
		{
			name: "an entry without a packages field gives no element",
			text: entry(without("packages")),
			want: nil,
		},
		{
			name: "an empty packages field is still an element",
			text: entry(with("packages", "  packages:")),
			want: []record.Field{{Line: 2, Value: ""}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := record.Packages(tc.text, "old-form", "encoding/json v1")

			require.Equal(t, tc.want, got, "expected the packages fields of the old form")
		})
	}
}
