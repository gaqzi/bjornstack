// Package drift finds the cites of go.md's sources whose text changed since
// their pinned commit.
package drift

import (
	"regexp"
	"strconv"
	"strings"
)

// Edits are the changes a patch makes, numbered by the old file.
type Edits struct {
	removed []int
	// addedAfter holds, for each added line, the old line it follows.
	addedAfter []int
}

var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+\d+(?:,(\d+))? @@`)

// ParsePatch reads the hunks of one file's unified diff. Whatever stands
// outside a hunk, such as a diff's file headers, is no change.
func ParsePatch(patch string) Edits {
	var edits Edits
	var next, oldLeft, newLeft int
	for line := range strings.SplitSeq(patch, "\n") {
		if m := hunkHeader.FindStringSubmatch(line); m != nil {
			next, oldLeft, newLeft = number(m[1]), count(m[2]), count(m[3])
			if oldLeft == 0 {
				next++ // an empty old range names the line before it
			}
			continue
		}
		if oldLeft <= 0 && newLeft <= 0 || strings.HasPrefix(line, `\`) {
			continue
		}
		switch {
		case strings.HasPrefix(line, "-"):
			edits.removed = append(edits.removed, next)
			next, oldLeft = next+1, oldLeft-1
		case strings.HasPrefix(line, "+"):
			edits.addedAfter = append(edits.addedAfter, next-1)
			newLeft--
		default:
			next, oldLeft, newLeft = next+1, oldLeft-1, newLeft-1
		}
	}
	return edits
}

// number reads digits the header pattern matched; one too large for an int
// reads as the largest.
func number(digits string) int {
	n, err := strconv.Atoi(digits)
	if err != nil {
		return int(^uint(0)>>1) - 1
	}
	return n
}

// count reads a hunk length, which a header leaves out when it is one.
func count(digits string) int {
	if digits == "" {
		return 1
	}
	return number(digits)
}

// Touches reports whether old lines start to end changed: one was removed, or
// lines were added between two of them.
func (e Edits) Touches(start, end int) bool {
	return e.removesIn(start, end) || e.addsWithin(start, end-1)
}

// TouchesSection is Touches for a section that runs to the next heading, so
// lines added after its last line are in it too.
func (e Edits) TouchesSection(start, end int) bool {
	return e.removesIn(start, end) || e.addsWithin(start, end)
}

func (e Edits) removesIn(first, last int) bool {
	for _, n := range e.removed {
		if first <= n && n <= last {
			return true
		}
	}
	return false
}

func (e Edits) addsWithin(first, last int) bool {
	for _, n := range e.addedAfter {
		if first <= n && n <= last {
			return true
		}
	}
	return false
}
