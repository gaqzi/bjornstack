// Package testname reads the name of a Go test function, so that every
// guard that judges such names reads them alike.
package testname

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Name is a test function's name read as languages/go.md test-names
// lays it out.
type Name struct {
	// Subject is the type, function or feature: what follows "Test" up
	// to the first "_".
	Subject string
	// Method is the part after the subject when it starts with a
	// capital, else "".
	Method string
	// Sentence holds every later part, one "_"-separated word each,
	// empty ones included.
	Sentence []string
}

// Split reads funcName, a name that starts with "Test". It judges
// nothing: any part may be empty or badly formed. A sentence that starts
// with a capitalised name has that name read as the method.
func Split(funcName string) Name {
	parts := strings.Split(strings.TrimPrefix(funcName, "Test"), "_")
	name := Name{Subject: parts[0], Sentence: parts[1:]}
	if len(name.Sentence) == 0 {
		return name
	}
	if first, _ := utf8.DecodeRuneInString(name.Sentence[0]); unicode.IsUpper(first) {
		name.Method, name.Sentence = name.Sentence[0], name.Sentence[1:]
	}
	return name
}
