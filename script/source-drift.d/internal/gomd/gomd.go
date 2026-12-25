// Package gomd reads languages/go.md: its rules, its Sources table and the
// cites on its Source lines.
package gomd

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Rule is a rule of go.md that has a Source line.
type Rule struct {
	// ID is the bold id the rule starts with.
	ID string
	// Source is the Source line on one line, without "Source:" and the
	// closing period.
	Source string
	// Differs reports that the rule has a "Differs:" line.
	Differs bool
}

// Row is a row of the Sources table.
type Row struct {
	// KeyCell and PinCell are the cells as written.
	KeyCell, PinCell string
	// Repo and Pin are the repository and commit the Pin cell starts with.
	// Both are empty for a row that is pinned by a date or records our own
	// decisions, which is never fetched.
	Repo, Pin string
}

// Table is the Sources table, each row under every key it lists.
type Table map[string]Row

var (
	ruleStart  = regexp.MustCompile(`^\*\*([^*]+)\.\*\*`)
	repoPin    = regexp.MustCompile("^`([^`/ ]+\\.[^`/ ]+/[^` ]+)` `([0-9a-f]{7,40})`")
	repoName   = regexp.MustCompile(`^[A-Za-z0-9.-]+\.[A-Za-z]+/[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)?$`)
	keyRange   = regexp.MustCompile(`^([A-Z]+)(\d+)-([A-Z]+)(\d+)$`)
	tableRule  = regexp.MustCompile(`^\|[-| :]+\|$`)
	sourcesTop = "## Sources"
)

// Rules returns the rules of md that have a Source line, in the order written.
func Rules(md string) []Rule {
	var rules []Rule
	var id string
	var source []string
	var differs, inSource bool
	flush := func() {
		if id != "" && len(source) > 0 {
			text := strings.TrimSuffix(strings.Join(source, " "), ".")
			rules = append(rules, Rule{ID: id, Source: text, Differs: differs})
		}
		id, source, differs, inSource = "", nil, false, false
	}
	for line := range strings.Lines(md) {
		line = strings.TrimSpace(line)
		start := ruleStart.FindStringSubmatch(line)
		switch {
		case start != nil:
			flush()
			id = start[1]
		case strings.HasPrefix(line, "#"):
			flush()
		case strings.HasPrefix(line, "Source:"):
			inSource = true
			source = append(source, strings.TrimSpace(strings.TrimPrefix(line, "Source:")))
		case strings.HasPrefix(line, "Differs:"):
			differs, inSource = true, false
		case line == "" || strings.HasPrefix(line, "Rows:"):
			inSource = false
		case inSource:
			source = append(source, line)
		}
	}
	flush()
	return rules
}

// Sources returns the table in md's "## Sources" section. A key range such as
// RN21-RN27 is listed under each key in it. It fails when a row pins a
// repository that is not a host and one or two names, none of them "." or "..",
// as such a name could change the request made for it.
func Sources(md string) (Table, error) {
	table := Table{}
	inSection := false
	for line := range strings.Lines(md) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			inSection = line == sourcesTop
			continue
		}
		if !inSection || !strings.HasPrefix(line, "|") || tableRule.MatchString(line) {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		if len(cells) < 3 || strings.TrimSpace(cells[0]) == "Key" {
			continue
		}
		row, err := newRow(strings.TrimSpace(cells[0]), strings.TrimSpace(cells[len(cells)-1]))
		if err != nil {
			return nil, err
		}
		for _, key := range keys(row.KeyCell) {
			table[key] = row
		}
	}
	return table, nil
}

func newRow(keyCell, pinCell string) (Row, error) {
	row := Row{KeyCell: keyCell, PinCell: pinCell}
	m := repoPin.FindStringSubmatch(pinCell)
	if m == nil {
		return row, nil
	}
	if !repoName.MatchString(m[1]) || hasDotSegment(m[1]) {
		return Row{}, fmt.Errorf("row %s: unacceptable repository %q", keyCell, m[1])
	}
	row.Repo, row.Pin = m[1], m[2]
	return row, nil
}

// hasDotSegment reports whether a slash-separated path has a "." or ".."
// segment.
func hasDotSegment(path string) bool {
	segments := strings.Split(path, "/")
	return slices.Contains(segments, ".") || slices.Contains(segments, "..")
}

func keys(cell string) []string {
	var all []string
	for key := range strings.SplitSeq(cell, ",") {
		all = append(all, expandRange(strings.TrimSpace(key))...)
	}
	return all
}

func expandRange(key string) []string {
	m := keyRange.FindStringSubmatch(key)
	if m == nil || m[1] != m[3] {
		return []string{key}
	}
	first, errFirst := strconv.Atoi(m[2])
	last, errLast := strconv.Atoi(m[4])
	if errFirst != nil || errLast != nil || first > last {
		return []string{key}
	}
	var all []string
	for n := first; n <= last; n++ {
		all = append(all, m[1]+strconv.Itoa(n))
	}
	return all
}
