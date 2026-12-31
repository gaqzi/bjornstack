package listing_test

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/bs/internal/gomagi"
	"github.com/gaqzi/bjornstack/bs/internal/listing"
)

type mutant struct {
	line, column                 int
	mutator, replacement, status string
}

type file struct {
	source  string
	mutants []mutant
}

// textOf lists a report of gomagi's that holds the files.
func textOf(t *testing.T, files map[string]file) string {
	t.Helper()
	encoded := map[string]any{}
	for name, f := range files {
		mutants := []any{}
		for _, m := range f.mutants {
			mutants = append(mutants, map[string]any{
				"mutatorName": m.mutator,
				"replacement": m.replacement,
				"location":    map[string]any{"start": map[string]any{"line": m.line, "column": m.column}},
				"status":      m.status,
			})
		}
		encoded[name] = map[string]any{"source": f.source, "mutants": mutants}
	}
	report, err := json.Marshal(map[string]any{"files": encoded})
	require.NoError(t, err, "setup: encode the report")
	read, err := gomagi.Read(report)
	require.NoError(t, err, "setup: read the report")

	return listing.Text(read)
}

func TestText_lists_an_uncaught_mutant_under_its_line(t *testing.T) {
	got := textOf(t, map[string]file{"calc/calc.go": {
		source:  "package calc\n\t\tif a && b {\n",
		mutants: []mutant{{line: 2, column: 6, mutator: "REMOVE_OPERANDS", replacement: "b", status: "Survived"}},
	}})

	require.Equal(t, "calc/calc.go:2\n    if a && b {\n      remove-operands: b\n", got,
		"expected the entry of the line")
}

func TestText_orders_entries_by_file_and_line_and_their_mutants_by_column(t *testing.T) {
	got := textOf(t, map[string]file{
		"b/b.go": {
			source:  "package b\nvar x = 1\n",
			mutants: []mutant{{line: 2, column: 9, mutator: "CHANGE_NUMBERS", replacement: "0", status: "Survived"}},
		},
		"a/a.go": {
			source: "package a\nvar x = 1\nvar y = 2\n",
			mutants: []mutant{
				{line: 3, column: 9, mutator: "CHANGE_NUMBERS", replacement: "3", status: "Survived"},
				{line: 2, column: 9, mutator: "CHANGE_NUMBERS", replacement: "0", status: "Survived"},
				{line: 3, column: 5, mutator: "REMOVE_STATEMENTS", replacement: "removed", status: "Survived"},
				{line: 3, column: 9, mutator: "CHANGE_NUMBERS", replacement: "1", status: "Survived"},
			},
		},
	})

	require.Equal(t, `a/a.go:2
    var x = 1
      change-numbers: 0
a/a.go:3
    var y = 2
      remove-statements: removed
      change-numbers: 3
      change-numbers: 1
b/b.go:2
    var x = 1
      change-numbers: 0
`, got, "expected one entry a line, in order, with ties as the report has them")
}

// inTurns returns, for each replacement, a mutant of column 2 and then one of
// column 1, all on one line.
func inTurns(replacements string) []listing.Mutant {
	var mutants []listing.Mutant
	for replacement := range strings.FieldsSeq(replacements) {
		mutants = append(mutants,
			listing.Mutant{File: "a.go", Line: 1, Column: 2, Code: "x", Kind: "second", Replacement: replacement},
			listing.Mutant{File: "a.go", Line: 1, Column: 1, Code: "x", Kind: "first", Replacement: replacement})
	}

	return mutants
}

// Sorting a dozen or fewer keeps ties in place by chance, so this line has
// more.
func TestText_keeps_many_ties_in_the_order_the_report_has_them(t *testing.T) {
	mutants := inTurns("a b c d e f g h i j")

	got := listing.Text(mutants)

	require.Equal(t, `a.go:1
    x
      first: a
      first: b
      first: c
      first: d
      first: e
      first: f
      first: g
      first: h
      first: i
      first: j
      second: a
      second: b
      second: c
      second: d
      second: e
      second: f
      second: g
      second: h
      second: i
      second: j
`, got, "expected each column's mutants as they came")
}

func TestText_prints_a_text_once_under_its_line(t *testing.T) {
	got := textOf(t, map[string]file{"a.go": {
		source: "for {\n",
		mutants: []mutant{
			{line: 1, column: 1, mutator: "FORCE_LOOPS", replacement: "false", status: "Survived"},
			{line: 1, column: 3, mutator: "REMOVE_BLOCKS", replacement: "{}", status: "Survived"},
			{line: 1, column: 5, mutator: "FORCE_LOOPS", replacement: "false", status: "Survived"},
		},
	}})

	require.Equal(t, "a.go:1\n    for {\n      force-loops: false\n      remove-blocks: {}\n", got,
		"expected the repeated text once")
}

func TestText_takes_each_status(t *testing.T) {
	const marker = "   (no test of its package runs this line)"
	of := func(statuses ...string) map[string]file {
		var mutants []mutant
		for i, status := range statuses {
			mutants = append(mutants, mutant{
				line: 1, column: i + 1, mutator: "CHANGE_NUMBERS", replacement: status, status: status,
			})
		}

		return map[string]file{"a.go": {source: "x := 1\n", mutants: mutants}}
	}
	cases := []struct {
		name     string
		statuses []string
		want     string
	}{
		{
			name:     "lists a survived mutant",
			statuses: []string{"Survived"},
			want:     "a.go:1\n    x := 1\n      change-numbers: Survived\n",
		},
		{
			name:     "marks a line whose listed mutants no test ran",
			statuses: []string{"NoCoverage", "Killed"},
			want:     "a.go:1" + marker + "\n    x := 1\n      change-numbers: NoCoverage\n",
		},
		{
			name:     "leaves the mark off when a listed mutant was run",
			statuses: []string{"NoCoverage", "Survived"},
			want:     "a.go:1\n    x := 1\n      change-numbers: NoCoverage\n      change-numbers: Survived\n",
		},
		{
			name:     "counts killed and timed out mutants as caught",
			statuses: []string{"Killed", "Timeout"},
			want:     "Mutants tried: 2. A test caught every one.\n",
		},
		{
			name:     "does not count a mutant that did not compile",
			statuses: []string{"CompileError", "Killed"},
			want:     "Mutants tried: 1. A test caught every one.\n",
		},
		{
			name:     "says there was nothing to mutate when none compiled",
			statuses: []string{"CompileError"},
			want:     "No changed line of Go to mutate.\n",
		},
		{
			name:     "says there was nothing to mutate without a mutant",
			statuses: []string{},
			want:     "No changed line of Go to mutate.\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := textOf(t, of(c.statuses...))

			require.Equal(t, c.want, got, "expected the text for %v", c.statuses)
		})
	}
}
