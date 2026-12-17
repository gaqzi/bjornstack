package gen

import (
	"fmt"
	"strings"
)

// indexGroup is one table of the guards block.
type indexGroup struct {
	kind, heading string
}

var indexGroups = []indexGroup{
	{"lint", "golangci-lint config (lint)"},
	{"analyzer", "Custom analyzer (analyzer)"},
	{"script", "Script"},
	{"convention", "Convention"},
}

// groupKind is the table a guard goes in: Convention for a conv-*
// guard, else its first kind, which must be lint, analyzer or script.
func groupKind(g guardInfo) (string, error) {
	if strings.HasPrefix(g.name, "conv-") {
		return "convention", nil
	}
	first, _, _ := strings.Cut(g.kind, "+")
	first = strings.TrimSpace(first)
	switch first {
	case "lint", "analyzer", "script":
		return first, nil
	}
	return "", fmt.Errorf("guard %s: kind %q starts with %q, not lint, analyzer or script", g.name, g.kind, first)
}

// renderIndex puts the guards block and the rule-ids block in the
// index README text.
func renderIndex(text string, guards []guardInfo, rows []catalogRow) (string, error) {
	anchors := map[string]string{}
	for _, r := range rows {
		anchors[r.id] = r.anchor
	}
	guardsBody, err := guardTables(guards, anchors)
	if err != nil {
		return "", err
	}
	for _, b := range []block{
		{"guards", "<!-- generated:guards -->\n" + guardsBody + "<!-- /generated:guards -->\n"},
		{"rule-ids", blockText("rule-ids", "Rule ids", ruleIDTable(guards, rows))},
	} {
		next, found, err := replaceBlock(text, b.part, b.text)
		if err != nil {
			return "", fmt.Errorf("index README.md: %w", err)
		}
		if !found {
			return "", fmt.Errorf("index README.md: no generated:%s block", b.part)
		}
		text = next
	}
	return text, nil
}

// guardTables renders one table per non-empty group, each followed by
// a blank line.
func guardTables(guards []guardInfo, anchors map[string]string) (string, error) {
	rowsByKind := map[string][]string{}
	for _, g := range guards {
		kind, err := groupKind(g)
		if err != nil {
			return "", err
		}
		var links []string
		for _, id := range g.ids {
			anchor, ok := anchors[id]
			if !ok {
				return "", fmt.Errorf("guard %s: rule id %s is not a row of catalog.md", g.name, id)
			}
			links = append(links, catalogLink(id, anchor))
		}
		rowsByKind[kind] = append(rowsByKind[kind], tableRow(
			guardLink(g.name),
			escapeCell(g.kind),
			escapeCell(g.status),
			escapeCell(g.summary),
			escapeCell(joinSources(g)),
			strings.Join(links, ", "),
		))
	}
	var b strings.Builder
	for _, group := range indexGroups {
		rows := rowsByKind[group.kind]
		if len(rows) == 0 {
			continue
		}
		b.WriteString("### " + group.heading + "\n\n")
		b.WriteString(tableHeader("Guard", "Kind", "Status", "Summary", "Rule and source", "Catalog rows"))
		b.WriteString(strings.Join(rows, ""))
		b.WriteString("\n")
	}
	return b.String(), nil
}

// joinSources joins the sources of a guard's rule ids with "; ",
// dropping each one's final period when there are several.
func joinSources(g guardInfo) string {
	sources := make([]string, len(g.ids))
	for i, id := range g.ids {
		sources[i] = g.source[id]
		if len(g.ids) > 1 {
			sources[i] = strings.TrimSuffix(sources[i], ".")
		}
	}
	return strings.Join(sources, "; ")
}

func guardLink(name string) string {
	return "[" + name + "](" + name + "/README.md)"
}

func catalogLink(id, anchor string) string {
	return "[" + id + "](catalog.md#" + anchor + ")"
}

// ruleIDTable renders a row for every catalog id some guard covers and
// for every uncovered (a) or (b) row, in catalog order.
func ruleIDTable(guards []guardInfo, rows []catalogRow) string {
	covered := coverage(guards)
	var b strings.Builder
	b.WriteString(tableHeader("Rule id", "Source", "Guards", "Guard covers", "Protocol keeps"))
	for _, r := range rows {
		coverers := covered[r.id]
		switch {
		case len(coverers) > 0:
			names := make([]string, len(coverers))
			for i, g := range coverers {
				names[i] = guardLink(g.name)
			}
			b.WriteString(tableRow(
				catalogLink(r.id, r.anchor),
				escapeCell(coverers[0].source[r.id]),
				strings.Join(names, ", "),
				perGuard(coverers, func(g guardInfo) string { return g.covers[r.id] }),
				perGuard(coverers, func(g guardInfo) string { return g.keeps[r.id] }),
			))
		case r.section != 'c':
			b.WriteString(tableRow(catalogLink(r.id, r.anchor), r.source, "none", "-", "-"))
		}
	}
	return b.String()
}

// perGuard is the one guard's text alone, or `<guard>: <text>` entries
// joined by <br> when several guards cover the id.
func perGuard(guards []guardInfo, text func(guardInfo) string) string {
	if len(guards) == 1 {
		return escapeCell(text(guards[0]))
	}
	entries := make([]string, len(guards))
	for i, g := range guards {
		entries[i] = g.name + ": " + escapeCell(text(g))
	}
	return strings.Join(entries, "<br>")
}
