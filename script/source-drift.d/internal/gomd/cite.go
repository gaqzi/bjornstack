package gomd

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Cite is one place in a fetched source that a Source line points at. It names
// a line range, a heading, or, with neither, the whole file.
type Cite struct {
	Key, Path  string
	Start, End int
	Heading    string
}

var (
	keyLines   = regexp.MustCompile(`^([A-Z]+):(\d+)(?:-(\d+))?$`)
	pathLines  = regexp.MustCompile(`^([^:]*)(?::(\d+)(?:-(\d+))?)?$`)
	identifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	evalNumber = regexp.MustCompile(`^\d+(?:[.-]\d+)*$`)
)

// keyFiles holds the keys that stand for one file.
var keyFiles = map[string]string{
	"TC":  "TestComments.md",
	"CRC": "CodeReviewComments.md",
	"G":   "go/guide.md",
	"D":   "go/decisions.md",
	"BP":  "go/best-practices.md",
	"U":   "style.md",
}

var skillDirs = map[string]string{
	"T":  "skills/golang-testing/",
	"TF": "skills/golang-stretchr-testify/",
	"EH": "skills/golang-error-handling/",
	"CX": "skills/golang-context/",
	"PL": "skills/golang-project-layout/",
	"SI": "skills/golang-structs-interfaces/",
	"SF": "skills/golang-safety/",
}

var jetBrainsFiles = map[string]string{
	"README.md":       "README.md",
	"SKILL.md":        "plugin/skills/use-modern-go/SKILL.md",
	"guidelines.json": "internal/guidelines/guidelines.json",
}

var eduardoGroups = map[string]string{
	"go-test-quality":   "skills/(testing)/",
	"go-context":        "skills/(code-quality)/",
	"go-error-handling": "skills/(code-quality)/",
}

// Cites reads a Source line. It returns the cites of fetched sources in the
// order written, and each row that is cited but not fetched once. It fails
// when a key has no row in the table ("no Sources row for <key>") or when a
// cite of a fetched source cannot be read.
func (t Table) Cites(source string) ([]Cite, []Row, error) {
	var cites []Cite
	var listed []Row
	for _, segment := range segments(tokens(source)) {
		named, rest, err := segmentKeys(segment)
		if err != nil {
			return nil, nil, fmt.Errorf("read Source %q: %w", source, err)
		}
		for i, key := range named {
			row, ok := t[key]
			if !ok {
				return nil, nil, fmt.Errorf("no Sources row for %s", key)
			}
			if row.Repo == "" {
				if !slices.Contains(listed, row) {
					listed = append(listed, row)
				}
				continue
			}
			var after []token
			if i == len(named)-1 {
				after = rest
			}
			found, err := keyCites(key, after)
			if err != nil {
				return nil, nil, fmt.Errorf("read Source %q: %w", source, err)
			}
			cites = append(cites, found...)
		}
	}
	return cites, listed, nil
}

func segments(all []token) [][]token {
	var split [][]token
	start := 0
	for i, t := range all {
		if t.kind == semicolon {
			split = append(split, all[start:i])
			start = i + 1
		}
	}
	split = append(split, all[start:])
	return slices.DeleteFunc(split, func(s []token) bool { return len(s) == 0 })
}

// segmentKeys splits a segment into the keys it starts with and what follows
// them, which belongs to the last key.
func segmentKeys(segment []token) ([]string, []token, error) {
	first := segment[0]
	if first.kind != word {
		return nil, nil, fmt.Errorf("%q starts with no key", first.text)
	}
	next := token{}
	if len(segment) > 1 {
		next = segment[1]
	}
	switch {
	case first.text == "owner" && next.kind == comma:
		return beadKeys(segment[2:])
	case first.text == "owner":
		return []string{"owner " + strings.TrimSuffix(next.text, "s")}, nil, nil
	case first.text == "coordinator":
		return []string{"coordinator " + next.text}, nil, nil
	}
	if m := keyLines.FindStringSubmatch(first.text); m != nil {
		return []string{m[1]}, segment, nil
	}
	named, rest := []string{first.text}, segment[1:]
	for len(rest) > 1 && (rest[0].kind == comma || rest[0].text == "and") && isKey(rest[1]) {
		named = append(named, rest[1].text)
		rest = rest[2:]
	}
	return named, rest, nil
}

// isKey reports whether a token after the first key names another one.
func isKey(t token) bool {
	_, oneFile := keyFiles[t.text]
	_, skill := skillDirs[t.text]
	return t.kind == word && (oneFile || skill || t.text == "JB" || t.text == "CU" || t.text == "ES")
}

func beadKeys(rest []token) ([]string, []token, error) {
	var named []string
	for _, t := range rest {
		if t.kind == word && strings.HasPrefix(t.text, "bs-") {
			named = append(named, t.text)
		}
	}
	if len(named) == 0 {
		return nil, nil, fmt.Errorf(`"owner," names no bead`)
	}
	return named, nil, nil
}

// keyCites reads what follows a fetched key. Nothing cites the whole file.
func keyCites(key string, rest []token) ([]Cite, error) {
	if len(rest) == 0 {
		file, ok := keyFiles[key]
		if !ok {
			return nil, fmt.Errorf("bare key %s names no file", key)
		}
		return []Cite{{Key: key, Path: file}}, nil
	}
	r := citeReader{key: key}
	for _, t := range rest {
		if err := r.read(t); err != nil {
			return nil, fmt.Errorf("cite %q of %s: %w", t.text, key, err)
		}
	}
	if len(r.cites) == 0 {
		return nil, fmt.Errorf("no cite of %s can be read", key)
	}
	return r.cites, nil
}

// citeReader reads the tokens after a key one by one. It is not safe for
// concurrent use.
type citeReader struct {
	key string
	// path is the last path cited, which a bare `:12` reuses.
	path    string
	inEvals bool
	cites   []Cite
}

func (r *citeReader) read(t token) error {
	switch t.kind {
	case comma, paren:
		return nil
	case quoted:
		return r.heading(t.text)
	case code:
		return r.codeSpan(t.text)
	default:
		return r.word(t.text)
	}
}

func (r *citeReader) heading(text string) error {
	file, ok := keyFiles[r.key]
	if !ok {
		return fmt.Errorf("a heading needs a key that stands for one file")
	}
	r.cites = append(r.cites, Cite{Key: r.key, Path: file, Heading: text})
	return nil
}

func (r *citeReader) codeSpan(text string) error {
	if r.key == "JB" && r.path != "" && identifier.MatchString(text) {
		return nil // a guideline id
	}
	m := pathLines.FindStringSubmatch(text)
	if m == nil {
		return fmt.Errorf("not a path")
	}
	if m[1] != "" {
		path, err := resolve(r.key, m[1])
		if err != nil {
			return err
		}
		r.path = path
	}
	if r.path == "" {
		return fmt.Errorf("no path before it")
	}
	return r.lines(r.key, r.path, m[2], m[3])
}

func (r *citeReader) word(text string) error {
	switch {
	case text == "and":
		return nil
	case text == "eval" || text == "evals":
		return r.evals()
	case r.inEvals && evalNumber.MatchString(text):
		return nil
	}
	m := keyLines.FindStringSubmatch(text)
	if m == nil || keyFiles[m[1]] == "" || m[1] != r.key {
		return fmt.Errorf("unknown cite form")
	}
	return r.lines(r.key, keyFiles[r.key], m[2], m[3])
}

func (r *citeReader) evals() error {
	dir, ok := skillDirs[r.key]
	if !ok {
		return fmt.Errorf("%s has no evals", r.key)
	}
	r.inEvals = true
	r.cites = append(r.cites, Cite{Key: r.key, Path: dir + "evals/evals.json"})
	return nil
}

// lines adds a cite of lines first to last of path; an empty first cites the
// whole file and an empty last the one line.
func (r *citeReader) lines(key, path, first, last string) error {
	cite := Cite{Key: key, Path: path}
	if first != "" {
		if last == "" {
			last = first
		}
		start, err := strconv.Atoi(first)
		if err != nil {
			return fmt.Errorf("line %q: %w", first, err)
		}
		end, err := strconv.Atoi(last)
		if err != nil {
			return fmt.Errorf("line %q: %w", last, err)
		}
		cite.Start, cite.End = start, end
	}
	r.cites = append(r.cites, cite)
	return nil
}

// resolve turns a path as go.md writes it into the path in key's repository.
func resolve(key, path string) (string, error) {
	if strings.HasPrefix(path, "/") || hasDotSegment(path) {
		return "", fmt.Errorf("path %q for %s could leave its directory", path, key)
	}
	if dir, ok := skillDirs[key]; ok {
		return dir + path, nil
	}
	switch key {
	case "CU":
		return "skills/" + path, nil
	case "ES":
		skill, _, _ := strings.Cut(path, "/")
		if group, ok := eduardoGroups[skill]; ok {
			return group + path, nil
		}
	case "JB":
		if file, ok := jetBrainsFiles[path]; ok {
			return file, nil
		}
	default:
		if path == keyFiles[key] {
			return path, nil
		}
	}
	return "", fmt.Errorf("unknown path %q for %s", path, key)
}
