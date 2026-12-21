package unscopedflow

import (
	"os"
	"path/filepath"
	"testing"
)

// Helper result with one unscoped return.
func logPath(t *testing.T, tmp bool) string {
	if tmp {
		return filepath.Join(t.TempDir(), "log.jsonl")
	}
	return "log.jsonl"
}

func TestResultOneUnscopedReturn(t *testing.T) {
	_ = os.WriteFile(logPath(t, true), nil, 0o600) // want `os.WriteFile in a test writes to a path not under t.TempDir\(\) or t.ArtifactDir\(\)`
}

// Parameter with one unscoped call site.
func writeOut(path string) {
	_ = os.WriteFile(path, nil, 0o600) // want `os.WriteFile in a test writes to a path not under t.TempDir\(\) or t.ArtifactDir\(\)`
}

func TestParameterOneUnscopedCallSite(t *testing.T) {
	writeOut(filepath.Join(t.TempDir(), "a"))
	writeOut("testdata/out")
}

// Field with another assignment.
type env struct{ reports string }

func fresh(t *testing.T) *env {
	e := &env{}
	e.reports = t.TempDir()
	return e
}

func TestFieldOtherAssignment(t *testing.T) {
	e := fresh(t)
	_ = os.MkdirAll(e.reports, 0o700) // want `os.MkdirAll in a test writes to a path not under t.TempDir\(\) or t.ArtifactDir\(\)`
}

func TestFieldAssignedElsewhere(t *testing.T) {
	e := &env{}
	e.reports = "testdata"
}

// Table: one entry sets the field to a fixed path.
func TestTableOneEntryUnscoped(t *testing.T) {
	tests := []struct {
		name string
		dir  string
	}{
		{name: "first", dir: t.TempDir()},
		{name: "second", dir: "testdata"},
	}

	for _, tc := range tests {
		_ = os.WriteFile(filepath.Join(tc.dir, "x"), nil, 0o600) // want `os.WriteFile in a test writes to a path not under t.TempDir\(\) or t.ArtifactDir\(\)`
	}
}
