// Package analyzer reports integer fields and parameters named for a
// time that do not end in its unit.
//
// Rule: languages/go.md time-external (heading "Time"), under
// convention v-time-unit-names in docs/guards/go-catalog.md
// ("Conventions that unlock guards"), catalog row c-time-external. An
// instant is a time.Time and a period a time.Duration; an integer that
// stands for either, as at a wire boundary, names its unit
// (TimeoutMillis, CreatedUnix).
package analyzer

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

// Analyzer is the timeunitnames check.
var Analyzer = &analysis.Analyzer{
	Name: "timeunitnames",
	Doc:  "reports integer fields and parameters named for a time without a unit suffix (languages/go.md time-external)",
	Run:  run,
}

// timeWords are the last words of a name that stand for a time.
var timeWords = []string{"timeout", "interval", "delay", "ttl", "age", "at", "deadline", "expiry"}

// unitWords are the last words that name a unit. A name ending in one
// passes; they are listed for the message and the tests, since no time
// word is a unit word.
var unitWords = []string{"nanos", "micros", "millis", "seconds", "minutes", "hours", "days", "unix"}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.StructType:
				check(pass, n.Fields, "field")
			case *ast.FuncType:
				check(pass, n.Params, "parameter")
			}
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, fields *ast.FieldList, kind string) {
	if fields == nil {
		return
	}
	for _, f := range fields.List {
		if !isInteger(pass.TypesInfo.TypeOf(f.Type)) {
			continue
		}
		for _, name := range f.Names {
			if word, ok := TimeWord(name.Name); ok {
				pass.Reportf(name.Pos(), "integer %s %s is named for a time (%s) but not its unit: use time.Time or time.Duration, or end the name in %s (c-time-external, languages/go.md time-external)",
					kind, name.Name, word, strings.Join(unitNames(), ", "))
			}
		}
	}
}

// TimeWord returns the time word a name ends in, if it ends in one.
// The last word is the last camel-case word (CreatedAt is Created, At;
// TTL is TTL; maxTTL is max, TTL) or, for an all-lower name, the name.
func TimeWord(name string) (string, bool) {
	last := strings.ToLower(lastWord(name))
	for _, w := range timeWords {
		if last == w {
			return w, true
		}
	}
	return "", false
}

// lastWord returns the last camel-case word of name: from the last
// upper-case letter that follows a lower-case letter or digit, or that
// starts a run of upper case followed by lower case (HTTPTimeout's
// Timeout); a name in one case is one word. Underscores split too.
func lastWord(name string) string {
	if i := strings.LastIndex(name, "_"); i >= 0 && i < len(name)-1 {
		name = name[i+1:]
	}
	r := []rune(name)
	start := 0
	for i := 1; i < len(r); i++ {
		prev, cur := r[i-1], r[i]
		next := rune(0)
		if i+1 < len(r) {
			next = r[i+1]
		}
		switch {
		case unicode.IsUpper(cur) && (unicode.IsLower(prev) || unicode.IsDigit(prev)):
			start = i
		case unicode.IsUpper(cur) && unicode.IsUpper(prev) && unicode.IsLower(next):
			start = i
		}
	}
	return string(r[start:])
}

// isInteger reports whether t is an unnamed integer type or a pointer
// to one. A named type (time.Duration, a project's Millis) carries its
// meaning in the type and is left alone.
func isInteger(t types.Type) bool {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	if _, ok := types.Unalias(t).(*types.Named); ok {
		return false
	}
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Info()&types.IsInteger != 0
}

func unitNames() []string {
	out := make([]string, len(unitWords))
	for i, w := range unitWords {
		out[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return out
}
