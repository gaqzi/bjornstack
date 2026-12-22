// Command bb-real-infra reports black-box test packages (a directory
// with _test.go files under the root's internal/test/ directory, the black-box
// path of languages/go.md bb-package) whose TestMain starts no
// infrastructure through testcontainers-go (catalog row
// c-bb-infra-real).
//
// It reports only when the nearest go.mod at or above the root directly
// requires an infrastructure client (infracheck.RequiresClient); without
// such a client, or without a go.mod, there is nothing to start.
//
// Usage: bb-real-infra [root]   (default: .)
// Exit 0 when clean, 1 when anything is reported, 2 on a read error,
// including a go.mod that does not parse.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	path, goMod, err := nearestGoMod(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if path == "" {
		return
	}
	required, err := infracheck.RequiresClient(path, goMod)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if !required {
		return
	}
	packages := map[string][]infracheck.File{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "vendor" || d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") && path != root) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") || !underTest(root, path) {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dir := filepath.Dir(path)
		packages[dir] = append(packages[dir], infracheck.File{Name: path, Src: src})
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	dirs := make([]string, 0, len(packages))
	for dir := range packages {
		dirs = append(dirs, dir)
	}
	slices.Sort(dirs)
	status := 0
	for _, dir := range dirs {
		for _, p := range infracheck.Check(packages[dir]) {
			if p.Line > 0 {
				fmt.Printf("%s:%d: %s\n", p.File, p.Line, p.Msg)
			} else {
				fmt.Printf("%s: %s\n", p.File, p.Msg)
			}
			status = 1
		}
	}
	os.Exit(status)
}

// nearestGoMod returns the path and content of the go.mod in root or, if
// it has none, in the closest directory above it. The path is empty when
// there is no go.mod up to the file system's root.
func nearestGoMod(root string) (string, []byte, error) {
	dir, err := filepath.Abs(root)
	if err != nil {
		return "", nil, fmt.Errorf("find the go.mod for %s: %w", root, err)
	}
	for {
		path := filepath.Join(dir, "go.mod")
		content, err := os.ReadFile(path)
		if err == nil {
			return path, content, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", nil, fmt.Errorf("read %s: %w", path, err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil, nil
		}
		dir = parent
	}
}

// underTest reports whether path is below root/internal/test/.
func underTest(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && strings.HasPrefix(filepath.ToSlash(rel), "internal/test/")
}
