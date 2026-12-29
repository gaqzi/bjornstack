// Package record checks a .bjornstack/conventions.md file against the
// fixed entry format of convention v-conventions-record
// (guards/go/catalog.md, "Conventions that unlock guards"), and
// fails an entry past its review-by date: catalog row
// c-old-forms-review, for strategies/recorded-old-forms.md
// review-record-periodically.
//
// An entry is a top-level list item. Its first line names the kind and
// the subject, and each field follows on its own line, indented:
//
//   - old-form: encoding/json v1
//     packages: internal/billing
//     why: v2 changes wire output
//     trigger: a full pass over the billing API
//     review-by: 2027-06-01
//
// The kinds are old-form (strategies/recorded-old-forms.md),
// exception (a local exception a languages/go.md rule names, such as
// layout-cmd) and deviation (a nolint the project agreed to, named by
// "(agreed <subject>)" in its reason). Every field is required, once. Text that is not a
// top-level list item (headings, prose) is left alone.
package record

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Problem is one finding, at a 1-based line of the file.
type Problem struct {
	Line int
	Msg  string
}

func (p Problem) String() string {
	return fmt.Sprintf("%d: %s", p.Line, p.Msg)
}

// Finding is the line that reports p in the record at path.
func (p Problem) Finding(path string) string {
	return fmt.Sprintf("%s:%s (c-old-forms-review, strategies/recorded-old-forms.md)", path, p)
}

// Kinds an entry may have.
var Kinds = []string{"old-form", "exception", "deviation"}

// Fields every entry carries, in the order problems name them.
var Fields = []string{"packages", "why", "trigger", "review-by"}

const dateLayout = time.DateOnly

var (
	entryLine = regexp.MustCompile(`^- ([a-z-]+):\s*(.*)$`)
	fieldLine = regexp.MustCompile(`^\s+([a-z-]+):\s*(.*)$`)
)

// Check returns the problems in text, a conventions record, on the day
// today. An entry whose review-by is before today is overdue.
func Check(text string, today time.Time) []Problem {
	entries, syntax := parse(text)
	var problems []Problem
	for _, e := range entries {
		for len(syntax) > 0 && syntax[0].Line < e.end {
			problems = append(problems, syntax[0])
			syntax = syntax[1:]
		}
		problems = append(problems, e.problems(today)...)
	}
	return append(problems, syntax...)
}

// parse returns the entries of text and the problems with its syntax,
// both in line order.
func parse(text string) ([]*entry, []Problem) {
	var entries []*entry
	var problems []Problem
	var current *entry
	finish := func(end int) {
		if current != nil {
			current.end = end
			entries = append(entries, current)
		}
		current = nil
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		n := i + 1
		switch {
		case strings.HasPrefix(line, "- "):
			finish(n)
			m := entryLine.FindStringSubmatch(line)
			if m == nil || !slices.Contains(Kinds, m[1]) {
				problems = append(problems, Problem{n, "entry does not start with \"- old-form: <subject>\", \"- exception: <subject>\" or \"- deviation: <subject>\""})
				continue
			}
			current = &entry{line: n, kind: m[1], subject: m[2], fields: map[string]Field{}}
			if m[2] == "" {
				problems = append(problems, Problem{n, fmt.Sprintf("%s entry names no subject", m[1])})
			}
		case current != nil && strings.TrimSpace(line) == "":
			finish(n)
		case current != nil:
			m := fieldLine.FindStringSubmatch(line)
			switch {
			case m == nil:
				problems = append(problems, Problem{n, "line in an entry is not \"<field>: <value>\""})
			case !slices.Contains(Fields, m[1]):
				problems = append(problems, Problem{n, fmt.Sprintf("unknown field %q; the fields are %s", m[1], strings.Join(Fields, ", "))})
			case current.has(m[1]):
				problems = append(problems, Problem{n, fmt.Sprintf("field %q given twice", m[1])})
			default:
				current.fields[m[1]] = Field{Line: n, Value: m[2]}
			}
		}
	}
	finish(len(lines) + 1)
	return entries, problems
}

// Subjects returns the subject of each top-level "- <kind>: <subject>"
// line in text, in order, trimmed.
func Subjects(text, kind string) []string {
	var subjects []string
	for _, line := range strings.Split(text, "\n") {
		if m := entryLine.FindStringSubmatch(line); m != nil && m[1] == kind {
			subjects = append(subjects, strings.TrimSpace(m[2]))
		}
	}
	return subjects
}

// Field is the value of an entry's field, at a 1-based line of the file.
type Field struct {
	Line  int
	Value string
}

// Packages returns the packages field of each entry of text that has the
// kind and the subject, in order. An entry without the field gives none.
func Packages(text, kind, subject string) []Field {
	entries, _ := parse(text)
	var fields []Field
	for _, e := range entries {
		if e.kind != kind || strings.TrimSpace(e.subject) != subject {
			continue
		}
		if f, ok := e.fields["packages"]; ok {
			fields = append(fields, f)
		}
	}
	return fields
}

type entry struct {
	line int
	// end is the line that closed the entry, one past the last line at
	// the end of the file.
	end     int
	kind    string
	subject string
	fields  map[string]Field
}

func (e *entry) has(name string) bool {
	_, ok := e.fields[name]
	return ok
}

func (e *entry) problems(today time.Time) []Problem {
	var problems []Problem
	for _, name := range Fields {
		f, ok := e.fields[name]
		switch {
		case !ok:
			problems = append(problems, Problem{e.line, fmt.Sprintf("%s entry has no %s field", e.kind, name)})
		case strings.TrimSpace(f.Value) == "":
			problems = append(problems, Problem{f.Line, fmt.Sprintf("field %s is empty", name)})
		}
	}
	f, ok := e.fields["review-by"]
	if !ok || strings.TrimSpace(f.Value) == "" {
		return problems
	}
	due, err := time.Parse(dateLayout, strings.TrimSpace(f.Value))
	if err != nil {
		return append(problems, Problem{f.Line, fmt.Sprintf("review-by %q is not a date (YYYY-MM-DD)", f.Value)})
	}
	if due.Before(today) {
		problems = append(problems, Problem{f.Line, fmt.Sprintf("%s %q was due for review on %s; review it, then move the date or migrate and remove the entry", e.kind, e.subject, f.Value)})
	}
	return problems
}
