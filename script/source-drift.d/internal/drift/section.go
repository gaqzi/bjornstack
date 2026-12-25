package drift

import (
	"regexp"
	"strings"
)

var (
	headingLine = regexp.MustCompile(`^ {0,3}(#{1,6})[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$`)
	fenceLine   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
)

// Section finds the first heading of markdown doc with the given text,
// ignoring code backticks in both, and returns its line number and that of the
// last line before the next heading of the same or a higher level. A heading in
// a fenced code block is none. ok is false when doc has no such heading.
func Section(doc, heading string) (start, end int, ok bool) {
	lines := strings.Split(strings.TrimSuffix(doc, "\n"), "\n")
	level, fence := 0, ""
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if m := fenceLine.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				fence = m[1]
			case strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "":
				fence = ""
			}
			continue
		}
		m := headingLine.FindStringSubmatch(line)
		if fence != "" || m == nil {
			continue
		}
		switch {
		case start != 0 && len(m[1]) <= level:
			return start, i, true
		case start == 0 && withoutBackticks(m[2]) == withoutBackticks(heading):
			start, level = i+1, len(m[1])
		}
	}
	if start == 0 {
		return 0, 0, false
	}
	return start, len(lines), true
}

func withoutBackticks(heading string) string {
	return strings.ReplaceAll(heading, "`", "")
}
