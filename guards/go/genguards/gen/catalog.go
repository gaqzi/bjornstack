package gen

import (
	"regexp"
	"strings"
	"unicode"
)

// catalogRow is one rule row of catalog.md.
type catalogRow struct {
	id, anchor, source string
	section            byte // 'a', 'b' or 'c'
}

var (
	sectionHeading = regexp.MustCompile(`^## \(([abc])\)`)
	idCell         = regexp.MustCompile(`^\| ([abc]-[A-Za-z0-9-]+)((?: \(\[[^\]]*\]\([^)]*\)\))*) \|`)
)

// parseCatalog lists the rule rows under the (a), (b) and (c) headings.
func parseCatalog(text string) []catalogRow {
	var rows []catalogRow
	var section byte
	anchor := ""
	for _, line := range splitLines(text) {
		if strings.HasPrefix(line, "## ") {
			section, anchor = 0, ""
			if m := sectionHeading.FindStringSubmatch(line); m != nil {
				section, anchor = m[1][0], headingAnchor(strings.TrimPrefix(line, "## "))
			}
			continue
		}
		m := idCell.FindStringSubmatch(line)
		if section == 0 || m == nil {
			continue
		}
		row := catalogRow{id: m[1], anchor: anchor, section: section}
		if cells := splitCells(line); len(cells) > 2 {
			row.source = cells[2]
		}
		rows = append(rows, row)
	}
	return rows
}

// headingAnchor is GitHub's anchor for a heading: lower case, spaces
// as hyphens, other punctuation dropped.
func headingAnchor(heading string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(heading) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// splitCells splits a table row at its unescaped pipes.
func splitCells(line string) []string {
	inner := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|")
	var cells []string
	start := 0
	for i := 0; i < len(inner); i++ {
		switch {
		case inner[i] == '\\':
			i++
		case inner[i] == '|':
			cells = append(cells, strings.TrimSpace(inner[start:i]))
			start = i + 1
		}
	}
	return append(cells, strings.TrimSpace(inner[start:]))
}

// coverage maps a rule id to the guards that cover it, in guard order.
func coverage(guards []guardInfo) map[string][]guardInfo {
	covered := map[string][]guardInfo{}
	for _, g := range guards {
		for _, id := range g.ids {
			covered[id] = append(covered[id], g)
		}
	}
	return covered
}

// linkCatalog rewrites the ID cell of each rule row a guard covers to
// the id followed by one link per covering guard, sorted by name.
func linkCatalog(text string, guards []guardInfo) string {
	covered := coverage(guards)
	lines := splitLines(text)
	inRules := false
	for i, line := range lines {
		if strings.HasPrefix(line, "## ") {
			inRules = sectionHeading.MatchString(line)
			continue
		}
		m := idCell.FindStringSubmatch(line)
		if !inRules || m == nil {
			continue
		}
		var links strings.Builder
		for _, g := range covered[m[1]] {
			links.WriteString(" ([" + g.name + "](" + g.name + "/README.md))")
		}
		lines[i] = "| " + m[1] + links.String() + " |" + line[len(m[0]):]
	}
	return joinWithNewline(lines)
}

func joinWithNewline(lines []string) string {
	return strings.Join(lines, "\n") + "\n"
}
