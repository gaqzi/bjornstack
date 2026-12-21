package gen

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// installedGolangciRel is the embedded config, relative to the guards directory.
const installedGolangciRel = "cmd/bs-guards-go/golangci.yml"

// file is one generated file: its path relative to the guards
// directory, its text on disk and the text it should have.
type file struct {
	rel, old, text string
}

// plan computes every file the generator owns, in the order they are
// reported (guard READMEs, README.md, catalog.md), and the FAIL line of
// each guard whose checks did not pass. It writes nothing.
func plan(dir string) ([]file, []string, error) {
	names, err := guardNames(dir)
	if err != nil {
		return nil, nil, err
	}
	var guards []guardInfo
	readmes := map[string]string{}
	for _, name := range names {
		text, err := readText(filepath.Join(dir, name, "README.md"))
		if err != nil {
			return nil, nil, err
		}
		info, err := parseReadme(name, text)
		if err != nil {
			return nil, nil, err
		}
		guards = append(guards, info)
		readmes[name] = text
	}
	indexText, err := readText(filepath.Join(dir, "README.md"))
	if err != nil {
		return nil, nil, err
	}
	catalogText, err := readText(filepath.Join(dir, "catalog.md"))
	if err != nil {
		return nil, nil, err
	}
	golangciText, err := readText(filepath.Join(dir, ".golangci.yml"))
	if err != nil {
		return nil, nil, err
	}
	rows := parseCatalog(catalogText)
	index, err := renderIndex(indexText, guards, rows)
	if err != nil {
		return nil, nil, err
	}

	logs, err := os.MkdirTemp("", "genguards-logs-")
	if err != nil {
		return nil, nil, fmt.Errorf("making the log directory: %w", err)
	}
	defer os.RemoveAll(logs)
	verdicts, err := runAll(dir, names, logs)
	if err != nil {
		return nil, nil, err
	}

	paths, err := readGoPaths()
	if err != nil {
		return nil, nil, err
	}
	guardByName := map[string]guardInfo{}
	for _, g := range guards {
		guardByName[g.name] = g
	}

	var files []file
	var failures []string
	for _, name := range names {
		checks, err := readChecks(logs, name)
		if err != nil {
			return nil, nil, err
		}
		if line := failLine(name, verdicts[name], len(checks)); line != "" {
			failures = append(failures, line)
		}
		if len(checks) == 0 {
			continue
		}
		text, err := renderGuardReadme(dir, guardByName[name], readmes[name], checks, logs, paths, rows)
		if err != nil {
			return nil, nil, err
		}
		files = append(files, file{rel: name + "/README.md", old: readmes[name], text: text})
	}
	installedPath := filepath.Join(dir, installedGolangciRel)
	installedOld, err := os.ReadFile(installedPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, nil, fmt.Errorf("reading %s: %w", installedPath, err)
	}
	files = append(files,
		file{rel: "README.md", old: indexText, text: index},
		file{rel: "catalog.md", old: catalogText, text: linkCatalog(catalogText, guards)},
		file{rel: installedGolangciRel, old: string(installedOld), text: installedGolangci(golangciText)},
	)
	return files, failures, nil
}

// renderGuardReadme regenerates the five blocks of one guard's README
// from its normalised checks and its tracked bad/ and good/ files.
func renderGuardReadme(dir string, info guardInfo, text string, checks []check, logs string, paths goPaths, rows []catalogRow) (string, error) {
	name := info.name
	guardDir := filepath.Join(dir, name)
	bad, err := trackedFiles(guardDir, "bad")
	if err != nil {
		return "", err
	}
	good, err := trackedFiles(guardDir, "good")
	if err != nil {
		return "", err
	}
	catalogLinks, err := ruleCatalogLinks(info, rows)
	if err != nil {
		return "", err
	}
	normalised, err := normaliseChecks(name, checks, guardDir, filepath.Join(logs, "bin"), paths, os.Getenv("HOME"))
	if err != nil {
		return "", err
	}
	rendered, err := applyBlocks(name, text, readmeBlocks(normalised, bad, good, catalogLinks))
	if err != nil {
		return "", err
	}
	return rendered, nil
}

// guardNames lists the guards under dir: every directory holding a
// good/ directory, which is run-all.sh's rule.
func guardNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("listing guards in %s: %w", dir, err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if !isDir(filepath.Join(dir, e.Name(), "good")) {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func readText(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	return string(b), nil
}

// failLine is the FAIL line for a guard, or "" when run-all passed it
// and logged checks for it.
func failLine(name string, v verdict, checks int) string {
	switch {
	case v.ok && checks > 0:
		return ""
	case v.ok:
		return fmt.Sprintf("FAIL %s: run-all logged no checks", name)
	case v.problems != "":
		return fmt.Sprintf("FAIL %s: %s", name, v.problems)
	case v.stderr != "":
		return fmt.Sprintf("FAIL %s: run-all printed no ok line; its stderr: %s", name, v.stderr)
	default:
		return fmt.Sprintf("FAIL %s: run-all printed no ok line", name)
	}
}
