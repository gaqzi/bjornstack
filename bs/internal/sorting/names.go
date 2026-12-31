package sorting

import (
	"fmt"
	"regexp"
	"strings"
)

// Names are the folder names of the projects that are not named, which nothing
// that is committed may hold.
type Names []string

// Committed are the group ids, titles and labels a committed report holds. A
// name in one of them is out already, so refusing it would protect nothing and
// stop every later run.
type Committed map[string]bool

// refused are the names that value may not hold: none when it is committed.
func (c Committed) refused(value string, unnamed Names) Names {
	if c[value] {
		return nil
	}

	return unnamed
}

// joints are the characters a folder name's words are joined with: a name
// written with one is the same name as written with another.
var joints = strings.NewReplacer("_", "-", ".", "-")

// Spelled is name as two writings of it are the same: in lower case, with - for
// _ and for the dot.
func Spelled(name string) string {
	return joints.Replace(strings.ToLower(name))
}

// check says which of the names the text holds as a whole word, in any case
// and with any of _ . - for another, calling the text what. It is nil when it
// holds none.
func (n Names) check(what, text string) error {
	return n.checkPart(what, text, text)
}

// checkPart is check where the names are looked for in part of the text alone.
func (n Names) checkPart(what, text, part string) error {
	for _, name := range n {
		word := regexp.MustCompile(`(^|[^\pL\pN])` + regexp.QuoteMeta(Spelled(name)) + `($|[^\pL\pN])`)
		if word.MatchString(Spelled(part)) {
			return fmt.Errorf("%s %s holds %s, the folder name of a project that is not named",
				what, Quoted(text), Quoted(name))
		}
	}

	return nil
}
