package main

// The guards of check that run in this process, so that they also run in a
// project that vendors its dependencies or has not installed the guards.
// Each returns one line per finding, its paths relative to the module's
// root.

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/suites"
	"github.com/gaqzi/bjornstack/guards/go/conv-conventions-record/record"
	"github.com/gaqzi/bjornstack/guards/go/conv-errors-is-as/identities"
)

// walkableRoot is root with its symlinks resolved, for a guard that walks
// the files under it: filepath.WalkDir does not enter a symlinked root.
func walkableRoot(root string) (string, error) {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("resolving the symlinks of the module root %s: %w", root, err)
	}
	return resolved, nil
}

func bbRealInfraFindings(module wholeModule) ([]string, error) {
	root, err := walkableRoot(module.root)
	if err != nil {
		return nil, err
	}
	problems, err := infracheck.CheckDir(root)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, p := range problems {
		p.File = relativeTo(root, p.File)
		lines = append(lines, p.String())
	}
	return lines, nil
}

func complianceNamesFindings(module wholeModule) ([]string, error) {
	pkgs, err := suites.Load(module.root, module.patterns...)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, f := range suites.Missing(pkgs) {
		f.Pos.Filename = relativeTo(module.root, f.Pos.Filename)
		lines = append(lines, f.String())
	}
	return lines, nil
}

func errorsIsAsFindings(module wholeModule) ([]string, error) {
	pkgs, err := identities.Load(module.root, module.patterns...)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, f := range identities.Unhandled(pkgs) {
		f.Pos.Filename = relativeTo(module.root, f.Pos.Filename)
		lines = append(lines, f.String())
	}
	return lines, nil
}

func agreedDeviationStepFindings(module wholeModule) ([]string, error) {
	root, err := walkableRoot(module.root)
	if err != nil {
		return nil, fmt.Errorf("agreed-deviation: %w", err)
	}
	findings, err := agreedDeviations(root)
	if err != nil {
		return nil, fmt.Errorf("agreed-deviation: %w", err)
	}
	var lines []string
	for _, f := range findings {
		f.Path = relativeTo(root, f.Path)
		lines = append(lines, f.String())
	}
	return lines, nil
}

// conventionsRecordFindings is the record's problems, its review dates
// judged as of now.
func conventionsRecordFindings(module wholeModule, now time.Time) ([]string, error) {
	text, err := os.ReadFile(filepath.Join(module.root, conventionsRecord))
	if err != nil {
		return nil, fmt.Errorf("reading the conventions record: %w", err)
	}
	// The day in UTC, as the conventions-record command takes it.
	today := now.UTC().Truncate(24 * time.Hour)
	var lines []string
	for _, p := range record.Check(string(text), today) {
		lines = append(lines, p.Finding(conventionsRecord))
	}
	return lines, nil
}

// relativeTo is path as seen from root, or path itself when it cannot be
// told from root, as an absolute path from a relative root.
func relativeTo(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}
