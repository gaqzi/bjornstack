package review

import (
	"regexp"
	"slices"
	"strings"
)

var (
	// noting matches a command that writes a note on a bead.
	noting = regexp.MustCompile(`\bbd comments add\b|\bbd note\b|--append-notes\b`)
	// word matches what a bead id can be a part of.
	word = regexp.MustCompile(`[A-Za-z0-9.-]+`)
	// beadID matches a word that is a bead id.
	beadID = regexp.MustCompile(`^[a-z][a-z0-9]*-[a-z0-9]+(\.[0-9]+)*$`)
)

// words returns the words of text, without what ends a sentence.
func words(text string) []string {
	found := word.FindAllString(text, -1)
	for i, w := range found {
		found[i] = strings.TrimRight(w, ".")
	}

	return found
}

// beads returns the bead ids that description names. A word such as re-review
// has the shape of one and is none.
func beads(description string) []string {
	return slices.DeleteFunc(words(description), func(w string) bool {
		return !beadID.MatchString(w) || strings.HasPrefix(w, "re-")
	})
}

// notes returns those of commands that write a note and hold a bead id that
// description names.
func notes(commands []string, description string) []string {
	named := beads(description)
	var found []string
	for _, command := range commands {
		if noting.MatchString(command) && slices.ContainsFunc(words(command), func(w string) bool {
			return slices.Contains(named, w)
		}) {
			found = append(found, command)
		}
	}

	return found
}
