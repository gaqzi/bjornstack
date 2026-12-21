// Package agreeddeviation checks convention v-agreed-deviation
// (guards/go/catalog.md, "Conventions that unlock guards"), checks row
// c-pbp-review: a nolint that deviates from a rule names, in its
// reason, an agreement `(agreed <name>)` that the project's
// .bjornstack/conventions.md holds as a "- deviation: <name>" entry.
//
// A nolint whose linters are all errcheck needs no agreement, since the
// blank assignment is the allowed case languages/go.md err-check names.
// A directive with no linter list is left to nolint-reason.
package agreeddeviation

import (
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Directive is one `//nolint:<linters>` comment with a linter list.
// Linters are lowercased; Reason is the text after the list's `//`.
type Directive struct {
	Line    int
	Linters []string
	Reason  string
}

// Finding is one nolint that deviates without an agreement in the
// record, at a 1-based line.
type Finding struct {
	Line int
	Msg  string
}

var (
	agreedName = regexp.MustCompile(`\(agreed ([a-z0-9]+(?:-[a-z0-9]+)*)\)`)
)

// ParseNolint parses comment, a line comment's text with its slashes,
// the way golangci-lint does. ok is false when it is no nolint
// directive. A bare nolint returns ok with nil linters. Otherwise
// linters are the lowercased names in the comma list after the colon,
// and reason is the text after the list's `//`, or "". The name all is
// returned as an item like any other; Check still asks for an
// agreement for it.
func ParseNolint(comment string) (linters []string, reason string, ok bool) {
	text, found := strings.CutPrefix(strings.TrimLeft(comment, "/ "), "nolint")
	if !found {
		return nil, "", false
	}
	if text == "" || text[0] == ' ' {
		return nil, "", true
	}
	text, found = strings.CutPrefix(text, ":")
	if !found {
		return nil, "", false
	}
	list, reason, _ := strings.Cut(text, "//")
	for _, name := range strings.Split(list, ",") {
		linters = append(linters, strings.ToLower(strings.TrimSpace(name)))
	}
	return linters, reason, true
}

// Directives returns the nolint comments with a linter list in src, the
// source of a Go file. Text inside strings is not read.
func Directives(src []byte) []Directive {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	var s scanner.Scanner
	// Syntax errors do not matter: the scanner still yields comments.
	s.Init(file, src, func(token.Position, string) {}, scanner.ScanComments)

	var found []Directive
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return found
		}
		if tok != token.COMMENT {
			continue
		}
		linters, reason, ok := ParseNolint(lit)
		if !ok || linters == nil {
			continue
		}
		found = append(found, Directive{
			Line:    fset.Position(pos).Line,
			Linters: linters,
			Reason:  reason,
		})
	}
}

// Check returns the findings for directives, given the subjects of the
// record's deviation entries.
func Check(directives []Directive, agreed []string) []Finding {
	var findings []Finding
	for _, d := range directives {
		if !slices.ContainsFunc(d.Linters, func(l string) bool { return l != "errcheck" }) {
			continue
		}
		linters := strings.Join(d.Linters, ",")
		m := agreedName.FindStringSubmatch(d.Reason)
		switch {
		case m == nil:
			findings = append(findings, Finding{d.Line, fmt.Sprintf("nolint:%s deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)", linters)})
		case !slices.Contains(agreed, m[1]):
			findings = append(findings, Finding{d.Line, fmt.Sprintf("nolint:%s names agreement %s, which .bjornstack/conventions.md has no \"- deviation: %s\" entry for (c-pbp-review)", linters, m[1], m[1])})
		}
	}
	return findings
}

// PathFinding is a Finding in a file.
type PathFinding struct {
	Finding

	Path string
}

// String is "<path>:<line>: <message>".
func (f PathFinding) String() string {
	return fmt.Sprintf("%s:%d: %s", f.Path, f.Line, f.Msg)
}

// CheckDir checks every Go file under dir, skipping directories that
// start with a dot, vendor and node_modules. Paths are dir joined with
// the file's path. It fails when dir or a file cannot be read.
func CheckDir(dir string, agreed []string) ([]PathFinding, error) {
	var findings []PathFinding
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != dir && (strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		for _, f := range Check(Directives(src), agreed) {
			findings = append(findings, PathFinding{Path: path, Finding: f})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("checking Go files under %s: %w", dir, err)
	}
	return findings, nil
}
