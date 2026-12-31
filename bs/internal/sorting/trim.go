package sorting

import (
	"regexp"
	"strings"
)

var (
	// blankLines separates the paragraphs of a note.
	blankLines = regexp.MustCompile(`\n\s*\n`)
	// ofFindings matches a paragraph that may say what became of a finding: one
	// that speaks of a finding or its severity, cites a rule, or says that
	// something is not fixed, deferred or left. It errs toward matching.
	ofFindings = regexp.MustCompile(`(?i)` + strings.Join([]string{
		`\bfinding`, `\breview`,
		`\b(must|should|major|minor|nit|blocker|severity)s?\b`,
		`\.md\b`, `\brules?\b`, `[a-z]#[a-z]`, `\b[a-z0-9]+(-[a-z0-9]+){2,}\b`,
		`\b(un|wont)?fix`, `\bresolv`, `\bdefer`, `\bleav`, `\bleft\b`, `\bstays?\b`, `\bremain`, `\bkeep`, `\bkept\b`,
		`\bas(-| )is\b`, `\bskip`, `\bpostpon`, `\blater\b`, `\bfollow[- ]?up`, `\bignor`, `\bdrop`, `\bdeclin`,
		`\breject`, `\baccept`, `\blet\b.*\bgo\b`, `\bwon['’]?t\b`, `\bwill not\b`, `\bout of scope\b`,
		`\bnot (done|doing|chang|address|handl|cover|tak|build|built|now|yet)`,
	}, "|"))
)

// cut returns the paragraphs of note that are about findings, and each that
// comes after one ending in a colon, with a blank line between them, and ""
// when there is none.
func cut(note string) string {
	var kept []string
	ledIn := false
	for _, paragraph := range blankLines.Split(note, -1) {
		if ledIn || ofFindings.MatchString(paragraph) {
			kept = append(kept, paragraph)
		}
		ledIn = strings.HasSuffix(strings.TrimSpace(paragraph), ":")
	}

	return strings.Join(kept, "\n\n")
}
