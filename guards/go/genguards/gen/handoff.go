package gen

import (
	"fmt"
	"regexp"
	"strings"
)

// handoff holds the bullets of a README's Protocol handoff: the rule
// ids in order and, per id, the source, what the guard covers and what
// the protocol keeps.
type handoff struct {
	ids                   []string
	source, covers, keeps map[string]string
}

var handoffItem = regexp.MustCompile(`^  - ([A-Za-z0-9_-]+)(?: (\([^)]*\)))?: (.*)$`)

// parseHandoff reads the lines of a Protocol handoff section. Under
// each of the Rule ids, Guard covers and Protocol keeps bullets, an
// item `  - <id>: <text>` may wrap onto lines indented four spaces. A
// Rule ids item may put a parenthetical qualifier after the id; it
// stays, in front of the text, in the stored source. firstLine is the
// README line number of lines[0]. A Rule ids item that does not read
// or a list item that does not read is an error naming the guard and the line, and so is a Rule ids id with no Guard covers or Protocol keeps entry.
func parseHandoff(name string, firstLine int, lines []string) (handoff, error) {
	h := handoff{source: map[string]string{}, covers: map[string]string{}, keeps: map[string]string{}}
	var items map[string]string
	listsIDs := false
	listName := ""
	last := ""
	for i, line := range lines {
		if strings.HasPrefix(line, "- ") {
			last = ""
			items, listsIDs = nil, false
			switch {
			case strings.HasPrefix(line, "- **Rule ids:**"):
				items, listsIDs, listName = h.source, true, "Rule ids"
			case strings.HasPrefix(line, "- **Guard covers:**"):
				items, listName = h.covers, "Guard covers"
			case strings.HasPrefix(line, "- **Protocol keeps:**"):
				items, listName = h.keeps, "Protocol keeps"
			}
			continue
		}
		if items == nil {
			continue
		}
		if m := handoffItem.FindStringSubmatch(line); m != nil {
			last = m[1]
			items[last] = strings.TrimSpace(m[3])
			if listsIDs && m[2] != "" {
				items[last] = m[2] + " " + items[last]
			}
			if listsIDs {
				h.ids = append(h.ids, last)
			}
			continue
		}
		if strings.HasPrefix(line, "  - ") {
			return handoff{}, fmt.Errorf("guard %s: README.md:%d: %s item cannot be read: %s", name, firstLine+i, listName, strings.TrimSpace(line))
		}
		if text := strings.TrimSpace(line); last != "" && strings.HasPrefix(line, "    ") && text != "" {
			items[last] += " " + text
			continue
		}
		last = ""
	}
	for _, id := range h.ids {
		if _, ok := h.covers[id]; !ok {
			return handoff{}, fmt.Errorf("guard %s: Rule ids item %s has no Guard covers entry", name, id)
		}
		if _, ok := h.keeps[id]; !ok {
			return handoff{}, fmt.Errorf("guard %s: Rule ids item %s has no Protocol keeps entry", name, id)
		}
	}
	return h, nil
}
