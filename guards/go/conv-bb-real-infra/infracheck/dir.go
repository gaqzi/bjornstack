package infracheck

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// CheckDir returns the problems of the black-box test packages under
// root's internal/test/ directory, the black-box path of
// languages/go.md bb-package, ordered by directory. A Problem's File is
// root joined with the file's path.
//
// It finds none unless the nearest go.mod at or above root directly
// requires an infrastructure client (RequiresClient); without such a
// client, or without a go.mod, there is nothing to start. It fails on a
// read error, including a go.mod that does not parse.
func CheckDir(root string) ([]Problem, error) {
	path, goMod, err := nearestGoMod(root)
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	required, err := RequiresClient(path, goMod)
	if err != nil {
		return nil, err
	}
	if !required {
		return nil, nil
	}
	packages := map[string][]File{}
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
		packages[dir] = append(packages[dir], File{Name: path, Src: src})
		return nil
	})
	if err != nil {
		return nil, err
	}
	dirs := make([]string, 0, len(packages))
	for dir := range packages {
		dirs = append(dirs, dir)
	}
	slices.Sort(dirs)
	var problems []Problem
	for _, dir := range dirs {
		problems = append(problems, Check(packages[dir])...)
	}
	return problems, nil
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
