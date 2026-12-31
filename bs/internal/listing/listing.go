// Package listing works out which changed lines bs-mutate lists, in what
// order, and how it prints them.
package listing

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Outcome is what the tests made of a mutant that was tried.
type Outcome int

const (
	// Caught is a mutant a test fails because of, or whose tests do not
	// end in time.
	Caught Outcome = iota + 1
	// NotCaught is a mutant the tests pass with.
	NotCaught
	// Unrun is a mutant on a line that no test of its package runs.
	Unrun
)

// Mutant is one small change to a line of code, and what the tests made of
// it.
type Mutant struct {
	File         string
	Line, Column int
	// Code is the line as the file holds it, before the change.
	Code        string
	Kind        string
	Replacement string
	Outcome     Outcome
}

// Text returns what bs-mutate prints for the mutants that were tried: an
// entry for each line with one that was not caught, ordered by file, line
// and column, or one line saying that there is none.
func Text(mutants []Mutant) string {
	missed := slices.DeleteFunc(slices.Clone(mutants), func(m Mutant) bool { return m.Outcome == Caught })
	switch {
	case len(mutants) == 0:
		return "No changed line of Go to mutate.\n"
	case len(missed) == 0:
		return fmt.Sprintf("Mutants tried: %d. A test caught every one.\n", len(mutants))
	}
	slices.SortStableFunc(missed, func(a, b Mutant) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Column, b.Column))
	})
	var out strings.Builder
	for _, line := range chunkByLine(missed) {
		out.WriteString(entry(line))
	}

	return out.String()
}

// entry returns the text of one line's mutants that were not caught.
func entry(mutants []Mutant) string {
	first := mutants[0]
	marker := "   (no test of its package runs this line)"
	if slices.ContainsFunc(mutants, func(m Mutant) bool { return m.Outcome != Unrun }) {
		marker = ""
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%s:%d%s\n    %s\n",
		first.File, first.Line, marker, strings.TrimLeftFunc(first.Code, unicode.IsSpace))
	printed := map[string]bool{}
	for _, m := range mutants {
		text := m.Kind + ": " + m.Replacement
		if !printed[text] {
			fmt.Fprintf(&out, "      %s\n", text)
		}
		printed[text] = true
	}

	return out.String()
}

// chunkByLine splits mutants, sorted by file and line, into those of each
// line.
func chunkByLine(mutants []Mutant) [][]Mutant {
	var lines [][]Mutant
	start := 0
	for i, m := range mutants {
		if m.File != mutants[start].File || m.Line != mutants[start].Line {
			lines = append(lines, mutants[start:i])
			start = i
		}
	}

	return append(lines, mutants[start:])
}
