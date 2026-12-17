package gen

import (
	"fmt"
	"regexp"
	"strings"
)

// fence returns the shortest run of at least three backticks that is
// longer than any backtick run in content.
func fence(content string) string {
	longest := 0
	for _, run := range regexp.MustCompile("`+").FindAllString(content, -1) {
		longest = max(longest, len(run))
	}
	return strings.Repeat("`", max(3, longest+1))
}

// fenced wraps content, which ends with a newline, in a fenced block
// with the given language tag.
func fenced(lang, content string) string {
	f := fence(content)
	return f + lang + "\n" + content + f + "\n"
}

// withNewline adds a final newline when the text has none.
func withNewline(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}

// blockText is a generated block: the marker line, the heading, a
// blank line, the body (which ends with a newline) and the closing
// marker line.
func blockText(part, heading, body string) string {
	return "<!-- generated:" + part + " -->\n## " + heading + "\n\n" + body + "<!-- /generated:" + part + " -->\n"
}

// replaceBlock swaps the block named part, marker lines included, for
// replacement. found is false when the text has no such block.
func replaceBlock(text, part, replacement string) (result string, found bool, err error) {
	open := "<!-- generated:" + part + " -->\n"
	closing := "<!-- /generated:" + part + " -->"
	i := strings.Index(text, open)
	if i < 0 {
		return text, false, nil
	}
	j := strings.Index(text[i:], closing)
	if j < 0 {
		return "", false, fmt.Errorf("the generated:%s block is not closed", part)
	}
	end := i + j + len(closing)
	if strings.HasPrefix(text[end:], "\n") {
		end++
	}
	return text[:i] + replacement + text[end:], true, nil
}

// escapeCell makes text safe inside a table cell.
func escapeCell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}

// tableHeader is the header and separator lines of a table.
func tableHeader(columns ...string) string {
	sep := make([]string, len(columns))
	for i := range sep {
		sep[i] = "---"
	}
	return "| " + strings.Join(columns, " | ") + " |\n|" + strings.Join(sep, "|") + "|\n"
}

// tableRow is one table row of already escaped cells.
func tableRow(cells ...string) string {
	return "| " + strings.Join(cells, " | ") + " |\n"
}
