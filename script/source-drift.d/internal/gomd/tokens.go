package gomd

import "strings"

type tokenKind int

const (
	word   tokenKind = iota + 1
	code             // `...`, without the backticks
	quoted           // "...", without the quotes
	paren            // (...)
	comma
	semicolon
)

type token struct {
	kind tokenKind
	text string
}

// tokens splits a Source line. A quoted heading may hold code spans, and a
// quote inside a code span does not end the heading.
func tokens(source string) []token {
	var all []token
	for i := 0; i < len(source); {
		var t token
		switch c := source[i]; c {
		case ' ':
			i++
			continue
		case ',':
			t, i = token{kind: comma, text: ","}, i+1
		case ';':
			t, i = token{kind: semicolon, text: ";"}, i+1
		case '`':
			t, i = span(source, i, code, '`')
		case '(':
			t, i = span(source, i, paren, ')')
		case '"':
			t, i = heading(source, i)
		default:
			end := strings.IndexAny(source[i:], " ,;`(\"")
			if end < 0 {
				end = len(source) - i
			}
			t, i = token{kind: word, text: source[i : i+end]}, i+end
		}
		all = append(all, t)
	}
	return all
}

// span reads from the opening byte at i to the closing one, and returns the
// token and where the next one starts. An unclosed span is a word, which no
// cite form accepts.
func span(source string, i int, kind tokenKind, closing byte) (token, int) {
	end := strings.IndexByte(source[i+1:], closing)
	if end < 0 {
		return token{kind: word, text: source[i:]}, len(source)
	}
	return token{kind: kind, text: source[i+1 : i+1+end]}, i + end + 2
}

func heading(source string, i int) (token, int) {
	inCode := false
	for j := i + 1; j < len(source); j++ {
		switch {
		case source[j] == '`':
			inCode = !inCode
		case source[j] == '"' && !inCode:
			return token{kind: quoted, text: source[i+1 : j]}, j + 1
		}
	}
	return token{kind: word, text: source[i:]}, len(source)
}
