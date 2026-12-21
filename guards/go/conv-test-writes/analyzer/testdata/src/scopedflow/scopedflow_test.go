package scopedflow

import (
	"os"
	"path/filepath"
	"testing"
)

// Helper result: every return is scoped.
func logPath(t *testing.T) string {
	return filepath.Join(t.TempDir(), "log.jsonl")
}

func TestHelperResultVariable(t *testing.T) {
	path := logPath(t)
	_ = os.WriteFile(path, nil, 0o600)
}

func TestHelperResultInline(t *testing.T) {
	_ = os.WriteFile(logPath(t), nil, 0o600)
}

// Parameter: every call site passes a scoped path.
func writeFile(t *testing.T, path, text string) {
	t.Helper()
	_ = os.WriteFile(path, []byte(text), 0o600)
}

func TestParameterAllCallSites(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "a"), "x")
	writeFile(t, filepath.Join(dir, "b"), "y")
}

// Field assigned only from t.TempDir() in a method.
type env struct{ reports string }

func fresh(t *testing.T) *env {
	e := &env{}
	e.reports = t.TempDir()
	return e
}

func TestFieldAssigned(t *testing.T) {
	e := fresh(t)
	_ = os.MkdirAll(e.reports, 0o700)
}

// Field set only through a composite-literal key.
type literalEnv struct{ out string }

func TestFieldCompositeLiteralKey(t *testing.T) {
	e := &literalEnv{out: t.TempDir()}
	_ = os.MkdirAll(e.out, 0o700)
}

// Suite field set in SetupSuite.
type suite struct {
	t   *testing.T
	dir string
}

func (s *suite) T() *testing.T { return s.t }

func (s *suite) SetupSuite() {
	s.dir = s.T().TempDir()
}

func (s *suite) TestNote() {
	_ = os.WriteFile(filepath.Join(s.dir, "note"), nil, 0o600)
}

// Chain: a helper result goes through a parameter into another helper.
func inner(p string) {
	_ = os.WriteFile(p, nil, 0o600)
}

func outer(q string) {
	inner(q)
}

func TestChainParameterToParameter(t *testing.T) {
	outer(t.TempDir())
}

func TestChainResultThroughParameter(t *testing.T) {
	outer(logPath(t))
}

// Recursion with every source scoped does not loop.
func scopedCountdown(t *testing.T, n int) string {
	if n > 0 {
		return filepath.Join(scopedCountdown(t, n-1), "x")
	}
	return t.TempDir()
}

func TestRecursionDoesNotLoop(t *testing.T) {
	_ = os.WriteFile(filepath.Join(t.TempDir(), "y"), nil, 0o600)
	_ = scopedCountdown(t, 2)
}

// Table: every entry sets the field to t.TempDir().
func TestTableEveryEntryScoped(t *testing.T) {
	tests := []struct {
		name string
		dir  string
	}{
		{name: "first", dir: t.TempDir()},
		{name: "second", dir: t.TempDir()},
	}

	for _, tc := range tests {
		_ = os.WriteFile(filepath.Join(tc.dir, "x"), nil, 0o600)
	}
}
