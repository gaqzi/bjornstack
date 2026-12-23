package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/gaqzi/bjornstack/guards/go/conv-conventions-record/record"
)

var packagePattern = regexp.MustCompile(`^[A-Za-z0-9._~+/-]*$`)

// exemptRecorded returns config without the new-stdlib findings for
// encoding/json that the conventions record in root asks for. With no
// record it returns config as it is. An error names the record.
func exemptRecorded(config []byte, root string) ([]byte, error) {
	file := filepath.Join(root, filepath.FromSlash(conventionsRecord))
	text, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the conventions record %s: %w", file, err)
	}
	paths, err := jsonV1Paths(string(text))
	if err != nil {
		return nil, fmt.Errorf("%s:%w", file, err)
	}
	return exemptJSONV1(config, paths)
}

// jsonV1Paths returns a path regexp, relative to the module root, for
// each package pattern that an encoding/json v1 old form in text names.
// An error starts with the line of the pattern it rejects.
func jsonV1Paths(text string) ([]string, error) {
	var paths []string
	for _, field := range record.Packages(text, "old-form", "encoding/json v1") {
		for _, pattern := range strings.Split(field.Value, ",") {
			pattern = strings.TrimSpace(pattern)
			if pattern == "" {
				continue
			}
			if path.IsAbs(pattern) || slices.Contains(strings.Split(pattern, "/"), "..") || !packagePattern.MatchString(pattern) {
				return nil, fmt.Errorf("%d: package pattern %q is not a path below the module root, such as ./internal/...", field.Line, pattern)
			}
			paths = append(paths, goFilesPath(path.Clean(pattern)))
		}
	}
	return paths, nil
}

// goFilesPath is the regexp of the Go files in the packages that the
// clean, module-relative pattern matches, read as go reads it, except
// that a leading ... takes no path that starts with a dot: it would
// reach ../, outside the module.
func goFilesPath(pattern string) string {
	switch pattern {
	case ".":
		return `^[^/]*\.go$`
	case "...":
		return `^[^.].*\.go$`
	}
	dir, below := strings.CutSuffix(pattern, "/...")
	expr := "^"
	if rest, leading := strings.CutPrefix(dir, "..."); leading {
		// The wildcard may be empty only if what follows it cannot
		// supply the leading dot itself.
		if strings.HasPrefix(rest, ".") {
			expr += `[^.].*`
		} else {
			expr += `([^.].*)?`
		}
		dir = rest
	}
	expr += strings.ReplaceAll(regexp.QuoteMeta(dir), `\.\.\.`, ".*")
	if below {
		expr += "(/.*)?"
	}
	return expr + `/[^/]*\.go$`
}

// exemptJSONV1 returns config with one exclusion rule per path for
// depguard's new-stdlib finding on encoding/json. It fails when there
// are paths and config has no linters.exclusions.rules list.
func exemptJSONV1(config []byte, paths []string) ([]byte, error) {
	if len(paths) == 0 {
		return config, nil
	}
	const list = "\n  exclusions:\n    rules:\n"
	before, after, found := bytes.Cut(config, []byte(list))
	if !found {
		return nil, fmt.Errorf("exempting %v: the config has no linters.exclusions.rules list", paths)
	}
	out := slices.Concat(before, []byte(list))
	for _, p := range paths {
		out = fmt.Appendf(out, "      - path: '%s'\n        linters: [depguard]\n        text: '^import ''encoding/json'' is not allowed from list ''new-stdlib'''\n", p)
	}
	return append(out, after...), nil
}
